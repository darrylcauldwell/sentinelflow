package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// knativeServingGVR is the GroupVersionResource for Knative Services.
var knativeServingGVR = schema.GroupVersionResource{
	Group:    "serving.knative.dev",
	Version:  "v1",
	Resource: "services",
}

// httpClient is a reusable HTTP client for outbound requests.
var httpClient = &http.Client{Timeout: 5 * time.Second}

// Cached environment variable lookups, resolved once at init.
var (
	eventGeneratorURL  = initEventGeneratorURL()
	knativeServiceName = initKnativeServiceName()
	commandNamespace   = initNamespace()
)

// initEventGeneratorURL returns the event-generator URL from env or a default.
func initEventGeneratorURL() string {
	if url := os.Getenv("EVENT_GENERATOR_URL"); url != "" {
		return url
	}
	return "http://event-generator.sentinelflow.svc.cluster.local/rate"
}

// initKnativeServiceName returns the Knative Service name from env or a default.
func initKnativeServiceName() string {
	if name := os.Getenv("KNATIVE_SERVICE_NAME"); name != "" {
		return name
	}
	return "sentiment-analyzer"
}

// initNamespace returns the target namespace from env or a default.
func initNamespace() string {
	if ns := os.Getenv("NAMESPACE"); ns != "" {
		return ns
	}
	return "sentinelflow"
}

// SetRateCommand represents a request to change the event generation rate.
type SetRateCommand struct {
	Type string `json:"type"`
	Rate int    `json:"rate"`
}

// SetTrafficCommand represents a request to change the traffic split.
type SetTrafficCommand struct {
	Type      string `json:"type"`
	V1Percent int    `json:"v1_percent"`
	V2Percent int    `json:"v2_percent"`
}

// CommandError is sent back to WebSocket clients when a command fails.
type CommandError struct {
	Type    string `json:"type"`
	Command string `json:"command"`
	Error   string `json:"error"`
}

// CommandRouter creates a command handler function for the given hub.
func CommandRouter(hub *Hub) func(msg json.RawMessage) {
	return func(msg json.RawMessage) {
		var base struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(msg, &base); err != nil {
			log.Printf("Error parsing command: %v", err)
			hub.BroadcastJSON(CommandError{
				Type:    "command_error",
				Command: "unknown",
				Error:   "invalid command format",
			})
			return
		}

		switch base.Type {
		case "set_rate":
			handleSetRate(msg, hub)
		case "set_traffic":
			handleSetTraffic(msg, hub)
		default:
			log.Printf("Unknown command type: %s", base.Type)
			hub.BroadcastJSON(CommandError{
				Type:    "command_error",
				Command: base.Type,
				Error:   "unknown command type",
			})
		}
	}
}

// handleSetRate sends an HTTP POST to the event-generator service to change
// the event generation rate.
func handleSetRate(msg json.RawMessage, hub *Hub) {
	var cmd SetRateCommand
	if err := json.Unmarshal(msg, &cmd); err != nil {
		log.Printf("Error parsing set_rate command: %v", err)
		hub.BroadcastJSON(CommandError{Type: "command_error", Command: "set_rate", Error: "invalid command payload"})
		return
	}

	if cmd.Rate < 0 {
		log.Printf("Invalid rate value: %d (must be non-negative)", cmd.Rate)
		hub.BroadcastJSON(CommandError{Type: "command_error", Command: "set_rate", Error: "rate must be non-negative"})
		return
	}

	log.Printf("Setting event generation rate to %d", cmd.Rate)

	payload, err := json.Marshal(map[string]int{"rate": cmd.Rate})
	if err != nil {
		log.Printf("Error marshaling rate payload: %v", err)
		hub.BroadcastJSON(CommandError{Type: "command_error", Command: "set_rate", Error: "internal error"})
		return
	}

	resp, err := httpClient.Post(eventGeneratorURL, "application/json", bytes.NewReader(payload))
	if err != nil {
		log.Printf("Error sending rate change to event-generator: %v", err)
		hub.BroadcastJSON(CommandError{Type: "command_error", Command: "set_rate", Error: "failed to reach event-generator"})
		return
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Printf("ERROR: failed to close response body: %v", err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Event-generator returned status %d for rate change", resp.StatusCode)
		hub.BroadcastJSON(CommandError{Type: "command_error", Command: "set_rate", Error: fmt.Sprintf("event-generator returned status %d", resp.StatusCode)})
		return
	}

	log.Printf("Event generation rate set to %d", cmd.Rate)
}

// handleSetTraffic patches the Knative Service traffic spec to split traffic
// between v1 and v2 revisions. Uses MergePatchType which replaces the entire
// traffic array -- the correct approach for Knative CRDs where strategic merge
// patch is not supported.
func handleSetTraffic(msg json.RawMessage, hub *Hub) {
	var cmd SetTrafficCommand
	if err := json.Unmarshal(msg, &cmd); err != nil {
		log.Printf("Error parsing set_traffic command: %v", err)
		hub.BroadcastJSON(CommandError{Type: "command_error", Command: "set_traffic", Error: "invalid command payload"})
		return
	}

	if cmd.V1Percent < 0 || cmd.V2Percent < 0 {
		log.Printf("Traffic percentages must be non-negative (got v1=%d, v2=%d)",
			cmd.V1Percent, cmd.V2Percent)
		hub.BroadcastJSON(CommandError{Type: "command_error", Command: "set_traffic", Error: "percentages must be non-negative"})
		return
	}

	if cmd.V1Percent+cmd.V2Percent != 100 {
		log.Printf("Traffic percentages must sum to 100 (got %d + %d = %d)",
			cmd.V1Percent, cmd.V2Percent, cmd.V1Percent+cmd.V2Percent)
		hub.BroadcastJSON(CommandError{Type: "command_error", Command: "set_traffic", Error: fmt.Sprintf("percentages must sum to 100, got %d", cmd.V1Percent+cmd.V2Percent)})
		return
	}

	knativeService := knativeServiceName
	namespace := commandNamespace

	log.Printf("Setting traffic split: v1=%d%%, v2=%d%%", cmd.V1Percent, cmd.V2Percent)

	dynClient, err := getDynamicClient()
	if err != nil {
		log.Printf("Error creating Kubernetes client: %v", err)
		hub.BroadcastJSON(CommandError{Type: "command_error", Command: "set_traffic", Error: "failed to create Kubernetes client"})
		return
	}

	// Build the traffic split patch as a full replacement of the traffic array.
	// MergePatchType (RFC 7386) replaces the entire array, which is what we
	// want for Knative CRDs that do not support strategic merge patch.
	traffic := []map[string]interface{}{
		{
			"revisionName": knativeService + "-v1",
			"percent":      int64(cmd.V1Percent),
		},
		{
			"revisionName": knativeService + "-v2",
			"percent":      int64(cmd.V2Percent),
		},
	}

	patch := map[string]interface{}{
		"spec": map[string]interface{}{
			"traffic": traffic,
		},
	}

	patchBytes, err := json.Marshal(patch)
	if err != nil {
		log.Printf("Error marshaling traffic patch: %v", err)
		hub.BroadcastJSON(CommandError{Type: "command_error", Command: "set_traffic", Error: "internal error"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err = dynClient.Resource(knativeServingGVR).Namespace(namespace).Patch(
		ctx,
		knativeService,
		types.MergePatchType,
		patchBytes,
		metav1.PatchOptions{},
	)
	if err != nil {
		log.Printf("Error patching Knative Service traffic: %v", err)
		hub.BroadcastJSON(CommandError{Type: "command_error", Command: "set_traffic", Error: "failed to patch traffic split"})
		return
	}

	log.Printf("Traffic split updated: v1=%d%%, v2=%d%%", cmd.V1Percent, cmd.V2Percent)

	// Broadcast the traffic update to connected clients.
	hub.BroadcastJSON(TrafficUpdate{
		Type:      "traffic_update",
		V1Percent: cmd.V1Percent,
		V2Percent: cmd.V2Percent,
	})
}

// getDynamicClient creates a Kubernetes dynamic client using in-cluster config
// or KUBECONFIG.
func getDynamicClient() (dynamic.Interface, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		// Fall back to KUBECONFIG.
		kubeconfig := os.Getenv("KUBECONFIG")
		if kubeconfig == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, fmt.Errorf("failed to get home directory: %w", err)
			}
			kubeconfig = filepath.Join(home, ".kube", "config")
		}
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
		if err != nil {
			return nil, fmt.Errorf("failed to build kubeconfig: %w", err)
		}
	}

	client, err := dynamic.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create dynamic client: %w", err)
	}

	return client, nil
}

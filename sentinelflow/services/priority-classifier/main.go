package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	cloudevents "github.com/cloudevents/sdk-go/v2"
	"github.com/darrylcauldwell/sentinelflow/shared/ceutil"
)

// Interaction represents an incoming customer interaction CloudEvent payload.
type Interaction struct {
	CustomerID string `json:"customer_id"`
	Message    string `json:"message"`
	Channel    string `json:"channel,omitempty"`
	Timestamp  string `json:"timestamp,omitempty"`
}

// PriorityResult is the outgoing CloudEvent payload after classification.
type PriorityResult struct {
	CustomerID       string   `json:"customer_id"`
	OriginalMessage  string   `json:"original_message"`
	Priority         string   `json:"priority"`
	ProcessingTimeMs int64    `json:"processing_time_ms"`
	KeywordsMatched  []string `json:"keywords_matched"`
}

// Priority keyword mappings ordered from most to least severe.
var priorityKeywords = map[string][]string{
	"critical": {"outage", "down", "emergency", "security breach", "data loss"},
	"high":     {"urgent", "broken", "not working", "angry", "escalate", "refund"},
	"medium":   {"issue", "problem", "help", "question", "confused"},
}

// sender is the shared CloudEvents sender, created once at startup.
var sender *ceutil.Sender

var priorityLevels = []string{"critical", "high", "medium"}

func classifyPriority(message string) (string, []string) {
	lower := strings.ToLower(message)

	// Check priorities in order of severity.
	for _, level := range priorityLevels {
		var matched []string
		for _, keyword := range priorityKeywords[level] {
			if strings.Contains(lower, keyword) {
				matched = append(matched, keyword)
			}
		}
		if len(matched) > 0 {
			return level, matched
		}
	}

	return "low", []string{}
}

func main() {
	sender = ceutil.NewSender()

	mux := http.NewServeMux()

	// Health endpoint.
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := fmt.Fprintf(w, `{"status":"healthy","service":"priority-classifier"}`); err != nil {
			return
		}
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := fmt.Fprintf(w, `{"status":"healthy","service":"priority-classifier"}`); err != nil {
			return
		}
	})

	// CloudEvent receiver endpoint.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			if _, err := fmt.Fprintf(w, `{"status":"healthy","service":"priority-classifier"}`); err != nil {
				return
			}
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		start := time.Now()

		// Parse incoming CloudEvent.
		event, err := cloudevents.NewEventFromHTTPRequest(r)
		if err != nil {
			log.Printf("ERROR: failed to parse CloudEvent: %v", err)
			http.Error(w, fmt.Sprintf("failed to parse CloudEvent: %v", err), http.StatusBadRequest)
			return
		}

		if event.Type() != "com.sentinelflow.interaction" {
			log.Printf("WARN: unexpected event type: %s", event.Type())
			http.Error(w, fmt.Sprintf("unexpected event type: %s", event.Type()), http.StatusBadRequest)
			return
		}

		if event.Data() == nil {
			log.Printf("ERROR: event data is nil")
			http.Error(w, "event data is empty", http.StatusBadRequest)
			return
		}

		var interaction Interaction
		if err := json.Unmarshal(event.Data(), &interaction); err != nil {
			log.Printf("ERROR: failed to unmarshal interaction data: %v", err)
			http.Error(w, fmt.Sprintf("failed to unmarshal data: %v", err), http.StatusBadRequest)
			return
		}

		if interaction.CustomerID == "" || interaction.Message == "" {
			log.Printf("ERROR: missing required fields (customer_id or message)")
			http.Error(w, "missing required fields: customer_id and message", http.StatusBadRequest)
			return
		}

		// Simulate processing delay (5-20ms).
		delay := time.Duration(5+rand.Intn(16)) * time.Millisecond
		time.Sleep(delay)

		// Classify priority.
		priority, matched := classifyPriority(interaction.Message)
		processingTime := time.Since(start).Milliseconds()

		result := PriorityResult{
			CustomerID:       interaction.CustomerID,
			OriginalMessage:  interaction.Message,
			Priority:         priority,
			ProcessingTimeMs: processingTime,
			KeywordsMatched:  matched,
		}

		log.Printf("Classified customer %s as %s (matched: %v, took %dms)",
			interaction.CustomerID, priority, matched, processingTime)

		// Send result CloudEvent to broker using the shared sender.
		if sender != nil {
			if err := sender.Send(
				"com.sentinelflow.priority.result",
				"sentinelflow/priority-classifier",
				result,
			); err != nil {
				log.Printf("ERROR: failed to send result event: %v", err)
				http.Error(w, "failed to forward event", http.StatusInternalServerError)
				return
			}
		}

		// Return the result as the HTTP response.
		var buf bytes.Buffer
		if err := json.NewEncoder(&buf).Encode(result); err != nil {
			http.Error(w, "encode error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := buf.WriteTo(w); err != nil {
			log.Printf("ERROR: failed to write response: %v", err)
		}
	})

	port := "8080"
	log.Printf("Priority classifier starting on port %s", port)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Graceful shutdown on SIGTERM/SIGINT.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		<-sigCh
		log.Println("Shutdown signal received")
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("HTTP server shutdown error: %v", err)
		}
	}()

	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("Failed to start server: %v", err)
	}
	log.Println("Priority classifier stopped")
}

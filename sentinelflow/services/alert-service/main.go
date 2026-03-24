package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	cloudevents "github.com/cloudevents/sdk-go/v2"
	"github.com/darrylcauldwell/sentinelflow/shared/ceutil"
)

// PriorityResult represents the incoming priority classification CloudEvent payload.
type PriorityResult struct {
	CustomerID       string   `json:"customer_id"`
	OriginalMessage  string   `json:"original_message"`
	Priority         string   `json:"priority"`
	ProcessingTimeMs int64    `json:"processing_time_ms"`
	KeywordsMatched  []string `json:"keywords_matched"`
}

// Alert is the outgoing CloudEvent payload for high/critical priority interactions.
type Alert struct {
	CustomerID   string `json:"customer_id"`
	Priority     string `json:"priority"`
	AlertType    string `json:"alert_type"`
	Message      string `json:"message"`
	Timestamp    string `json:"timestamp"`
	Acknowledged bool   `json:"acknowledged"`
}

// sender is the shared CloudEvents sender, created once at startup.
var sender *ceutil.Sender

func main() {
	sender = ceutil.NewSender()

	mux := http.NewServeMux()

	// Health endpoint.
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := fmt.Fprintf(w, `{"status":"healthy","service":"alert-service"}`); err != nil {
			return
		}
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := fmt.Fprintf(w, `{"status":"healthy","service":"alert-service"}`); err != nil {
			return
		}
	})

	// CloudEvent receiver endpoint.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			if _, err := fmt.Fprintf(w, `{"status":"healthy","service":"alert-service"}`); err != nil {
				return
			}
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Parse incoming CloudEvent.
		event, err := cloudevents.NewEventFromHTTPRequest(r)
		if err != nil {
			log.Printf("ERROR: failed to parse CloudEvent: %v", err)
			http.Error(w, fmt.Sprintf("failed to parse CloudEvent: %v", err), http.StatusBadRequest)
			return
		}

		if event.Type() != "com.sentinelflow.priority.result" {
			log.Printf("WARN: unexpected event type: %s", event.Type())
			http.Error(w, fmt.Sprintf("unexpected event type: %s", event.Type()), http.StatusBadRequest)
			return
		}

		if event.Data() == nil {
			log.Printf("ERROR: event data is nil")
			http.Error(w, "event data is empty", http.StatusBadRequest)
			return
		}

		var priorityResult PriorityResult
		if err := json.Unmarshal(event.Data(), &priorityResult); err != nil {
			log.Printf("ERROR: failed to unmarshal priority result data: %v", err)
			http.Error(w, fmt.Sprintf("failed to unmarshal data: %v", err), http.StatusBadRequest)
			return
		}

		if priorityResult.CustomerID == "" || priorityResult.Priority == "" {
			log.Printf("ERROR: missing required fields (customer_id or priority)")
			http.Error(w, "missing required fields: customer_id and priority", http.StatusBadRequest)
			return
		}

		// Only generate alerts for high or critical priority.
		if priorityResult.Priority != "high" && priorityResult.Priority != "critical" {
			log.Printf("Skipping alert for customer %s (priority: %s)", priorityResult.CustomerID, priorityResult.Priority)
			w.WriteHeader(http.StatusOK)
			return
		}

		// Determine alert type based on priority.
		alertType := "escalation"
		if priorityResult.Priority == "critical" {
			alertType = "immediate"
		}

		now := time.Now().UTC()
		alert := Alert{
			CustomerID:   priorityResult.CustomerID,
			Priority:     priorityResult.Priority,
			AlertType:    alertType,
			Message:      fmt.Sprintf("Customer %s requires %s attention: %s", priorityResult.CustomerID, alertType, priorityResult.OriginalMessage),
			Timestamp:    now.Format(time.RFC3339),
			Acknowledged: false,
		}

		log.Printf("Generated %s alert for customer %s (priority: %s)",
			alertType, priorityResult.CustomerID, priorityResult.Priority)

		// Send alert CloudEvent to broker using the shared sender.
		if sender != nil {
			if err := sender.Send(
				"com.sentinelflow.alert",
				"sentinelflow/alert-service",
				alert,
			); err != nil {
				log.Printf("ERROR: failed to send alert event: %v", err)
				http.Error(w, "failed to forward event", http.StatusInternalServerError)
				return
			}
		}

		// Return the alert as the HTTP response.
		var buf bytes.Buffer
		if err := json.NewEncoder(&buf).Encode(alert); err != nil {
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
	log.Printf("Alert service starting on port %s", port)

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
	log.Println("Alert service stopped")
}

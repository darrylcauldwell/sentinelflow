package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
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

// SentimentResult represents the outgoing sentiment analysis result.
type SentimentResult struct {
	CustomerID       string  `json:"customer_id"`
	OriginalMessage  string  `json:"original_message"`
	Sentiment        string  `json:"sentiment"`
	Confidence       float64 `json:"confidence"`
	Version          string  `json:"version"`
	ProcessingTimeMs int64   `json:"processing_time_ms"`
}

var (
	positiveKeywords = map[string]bool{
		"great":     true,
		"excellent": true,
		"love":      true,
		"amazing":   true,
		"fantastic": true,
		"wonderful": true,
		"happy":     true,
		"thank":     true,
		"perfect":   true,
		"awesome":   true,
	}

	negativeKeywords = map[string]bool{
		"terrible":     true,
		"awful":        true,
		"hate":         true,
		"horrible":     true,
		"worst":        true,
		"angry":        true,
		"frustrated":   true,
		"disappointed": true,
		"broken":       true,
		"useless":      true,
	}
)

// sender is the shared CloudEvents sender, created once at startup.
var sender *ceutil.Sender

func main() {
	version := os.Getenv("VERSION")
	if version == "" {
		version = "v1"
	}

	sender = ceutil.NewSender()

	mux := http.NewServeMux()

	// Health endpoint.
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := fmt.Fprintf(w, `{"status":"ok","version":"%s"}`, version); err != nil {
			return
		}
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := fmt.Fprintf(w, `{"status":"ok","version":"%s"}`, version); err != nil {
			return
		}
	})

	// CloudEvent receiver on POST /.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			if _, err := fmt.Fprintf(w, `{"service":"sentiment-analyzer","version":"%s"}`, version); err != nil {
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
			http.Error(w, "invalid CloudEvent", http.StatusBadRequest)
			return
		}

		if event.Type() != "com.sentinelflow.interaction" {
			log.Printf("ignoring event type: %s", event.Type())
			w.WriteHeader(http.StatusOK)
			return
		}

		if event.Data() == nil {
			log.Printf("ERROR: event data is nil")
			http.Error(w, "event data is empty", http.StatusBadRequest)
			return
		}

		var interaction Interaction
		if err := json.Unmarshal(event.Data(), &interaction); err != nil {
			log.Printf("ERROR: failed to unmarshal event data: %v", err)
			http.Error(w, "invalid event data", http.StatusBadRequest)
			return
		}

		if interaction.CustomerID == "" || interaction.Message == "" {
			log.Printf("ERROR: missing required fields (customer_id or message)")
			http.Error(w, "missing required fields: customer_id and message", http.StatusBadRequest)
			return
		}

		// Simulate processing delay (10-50ms).
		delay := time.Duration(10+rand.Intn(41)) * time.Millisecond
		time.Sleep(delay)

		// Perform keyword-based sentiment analysis.
		sentiment, confidence := analyzeSentiment(interaction.Message)

		processingTime := time.Since(start).Milliseconds()

		result := SentimentResult{
			CustomerID:       interaction.CustomerID,
			OriginalMessage:  interaction.Message,
			Sentiment:        sentiment,
			Confidence:       confidence,
			Version:          version,
			ProcessingTimeMs: processingTime,
		}

		log.Printf("[%s] customer=%s sentiment=%s confidence=%.2f time=%dms",
			version, interaction.CustomerID, sentiment, confidence, processingTime)

		// Send the result CloudEvent using the shared sender.
		if sender != nil {
			if err := sender.Send(
				"com.sentinelflow.sentiment.result",
				fmt.Sprintf("sentiment-service/%s", version),
				result,
			); err != nil {
				log.Printf("ERROR: failed to send result event: %v", err)
				http.Error(w, "failed to forward event", http.StatusInternalServerError)
				return
			}
		}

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
	log.Printf("sentiment-%s listening on :%s", version, port)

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
		log.Fatalf("server failed: %v", err)
	}
	log.Println("sentiment-v1 stopped")
}

// analyzeSentiment counts positive and negative keyword matches in the message
// and returns a sentiment label with a confidence score.
func analyzeSentiment(message string) (string, float64) {
	words := strings.Fields(strings.ToLower(message))
	totalWords := len(words)
	if totalWords == 0 {
		return "neutral", 0.0
	}

	positiveCount := 0
	negativeCount := 0

	for _, word := range words {
		cleaned := strings.Trim(word, ".,!?;:'\"()-")
		if positiveKeywords[cleaned] {
			positiveCount++
		}
		if negativeKeywords[cleaned] {
			negativeCount++
		}
	}

	score := positiveCount - negativeCount

	var sentiment string
	switch {
	case score > 0:
		sentiment = "positive"
	case score < 0:
		sentiment = "negative"
	default:
		sentiment = "neutral"
	}

	confidence := math.Abs(float64(score)) / float64(totalWords)
	if confidence > 1.0 {
		confidence = 1.0
	}

	confidence = math.Round(confidence*100) / 100

	return sentiment, confidence
}

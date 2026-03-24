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
	"sync"
	"syscall"
	"time"

	cloudevents "github.com/cloudevents/sdk-go/v2"
	"github.com/google/uuid"
)

// InteractionEvent is the CloudEvent data payload.
type InteractionEvent struct {
	CustomerID string `json:"customer_id"`
	Message    string `json:"message"`
	Timestamp  string `json:"timestamp"`
	Channel    string `json:"channel"`
}

// RateRequest is the JSON body for the POST /rate endpoint.
type RateRequest struct {
	Rate float64 `json:"rate"`
}

// RateResponse is the JSON response from POST /rate.
type RateResponse struct {
	Rate    float64 `json:"rate"`
	Message string  `json:"message"`
}

var channels = []string{"email", "chat", "phone", "social"}

var messageTemplates = []string{
	// Positive sentiment
	"I absolutely love your product, it has changed my life!",
	"Thank you for the excellent customer service today.",
	"Your team went above and beyond to help me resolve my issue.",
	"I would highly recommend your service to all my friends.",
	"The new update is fantastic, great work!",
	"I am very satisfied with my recent purchase.",
	"Your support agent was incredibly helpful and patient.",
	// Negative sentiment
	"I am extremely disappointed with the quality of service.",
	"This is the worst experience I have ever had with a company.",
	"I have been waiting for over an hour and nobody has helped me.",
	"Your product broke after just one week of use.",
	"I want a full refund immediately, this is unacceptable.",
	"The billing error still has not been resolved after three calls.",
	"I am considering switching to a competitor.",
	// Neutral sentiment
	"I would like to check the status of my recent order.",
	"Can you provide information about your return policy?",
	"I need to update my shipping address for order 12345.",
	"What are your business hours for the downtown location?",
	"I have a question about my account balance.",
	"Could you send me a copy of my latest invoice?",
}

func main() {
	brokerURL := os.Getenv("K_SINK")
	if brokerURL == "" {
		brokerURL = os.Getenv("BROKER_URL")
	}
	if brokerURL == "" {
		brokerURL = "http://broker-ingress.knative-eventing.svc.cluster.local/sentinelflow/sentinelflow-broker"
	}

	log.Printf("Event generator starting, broker URL: %s", brokerURL)

	ceClient, err := cloudevents.NewClientHTTP(cloudevents.WithTarget(brokerURL))
	if err != nil {
		log.Fatalf("Failed to create CloudEvents client: %v", err)
	}

	gen := &generator{
		ceClient: ceClient,
		rate:     0,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/rate", gen.handleRate)
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/healthz", handleHealth)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		gen.run(ctx)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		<-sigCh
		log.Println("Shutdown signal received")
		cancel()

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("HTTP server shutdown error: %v", err)
		}
	}()

	log.Println("Listening on :8080")
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("HTTP server error: %v", err)
	}

	wg.Wait()
	log.Println("Event generator stopped")
}

type generator struct {
	ceClient cloudevents.Client
	mu       sync.RWMutex
	rate     float64 // events per second
}

func (g *generator) getRate() float64 {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.rate
}

func (g *generator) setRate(r float64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.rate = r
}

func (g *generator) run(ctx context.Context) {
	// Start with no ticker (rate 0 means idle).
	var ticker *time.Ticker
	var tickCh <-chan time.Time

	// Poll for rate changes every 200ms when idle.
	pollInterval := 200 * time.Millisecond
	pollTicker := time.NewTicker(pollInterval)
	defer pollTicker.Stop()

	currentRate := float64(0)

	for {
		select {
		case <-ctx.Done():
			if ticker != nil {
				ticker.Stop()
			}
			return

		case <-tickCh:
			g.sendEvent(ctx)

		case <-pollTicker.C:
			newRate := g.getRate()
			if newRate != currentRate {
				currentRate = newRate
				if ticker != nil {
					ticker.Stop()
					tickCh = nil
				}
				if currentRate > 0 {
					interval := time.Duration(float64(time.Second) / currentRate)
					if interval < time.Microsecond {
						interval = time.Microsecond
					}
					ticker = time.NewTicker(interval)
					tickCh = ticker.C
					log.Printf("Rate changed to %.1f events/sec (interval %v)", currentRate, interval)
				} else {
					log.Println("Rate set to 0, generation paused")
				}
			}
		}
	}
}

func (g *generator) sendEvent(ctx context.Context) {
	event := cloudevents.NewEvent()
	event.SetID(uuid.New().String())
	event.SetType("com.sentinelflow.interaction")
	event.SetSource("event-generator")
	event.SetTime(time.Now())

	data := InteractionEvent{
		CustomerID: fmt.Sprintf("cust-%03d", rand.Intn(1000)),
		Message:    messageTemplates[rand.Intn(len(messageTemplates))],
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Channel:    channels[rand.Intn(len(channels))],
	}

	if err := event.SetData(cloudevents.ApplicationJSON, data); err != nil {
		log.Printf("Failed to set event data: %v", err)
		return
	}

	result := g.ceClient.Send(ctx, event)
	if cloudevents.IsUndelivered(result) {
		log.Printf("Failed to send event: %v", result)
	}
}

func (g *generator) handleRate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid JSON: %v", err), http.StatusBadRequest)
		return
	}

	if req.Rate < 0 || req.Rate > 1000 {
		http.Error(w, "Rate must be between 0 and 1000", http.StatusBadRequest)
		return
	}

	g.setRate(req.Rate)

	resp := RateResponse{
		Rate:    req.Rate,
		Message: fmt.Sprintf("Event generation rate set to %.1f events/sec", req.Rate),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("ERROR: failed to encode response: %v", err)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(map[string]string{"status": "ok"}); err != nil {
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if _, err := buf.WriteTo(w); err != nil {
		log.Printf("ERROR: failed to write response: %v", err)
	}
}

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

// InteractionEvent is the inbound CloudEvent data for a customer interaction.
type InteractionEvent struct {
	InteractionID string `json:"interaction_id"`
	CustomerID    string `json:"customer_id"`
	Channel       string `json:"channel"`
	Message       string `json:"message"`
	Timestamp     string `json:"timestamp"`
}

// SentimentResult is the outbound CloudEvent data produced by this service.
type SentimentResult struct {
	InteractionID string  `json:"interaction_id"`
	CustomerID    string  `json:"customer_id"`
	Channel       string  `json:"channel"`
	Message       string  `json:"message"`
	Sentiment     string  `json:"sentiment"`
	Score         float64 `json:"score"`
	Confidence    float64 `json:"confidence"`
	Version       string  `json:"version"`
	ProcessedAt   string  `json:"processed_at"`
}

// Keyword lists -- v2 extends v1 with additional terms.
var positiveKeywords = []string{
	// v1 keywords
	"good", "great", "excellent", "amazing", "happy", "love", "fantastic",
	"wonderful", "pleased", "thank",
	// v2 additions
	"satisfied", "recommend", "helpful", "resolved", "quick",
}

var negativeKeywords = []string{
	// v1 keywords
	"bad", "terrible", "awful", "hate", "angry", "frustrated", "poor",
	"horrible", "disappointed", "worst",
	// v2 additions
	"slow", "wait", "never", "refund", "complaint",
}

var positiveKeywordSet map[string]bool
var negativeKeywordSet map[string]bool

func init() {
	positiveKeywordSet = make(map[string]bool, len(positiveKeywords))
	for _, kw := range positiveKeywords {
		positiveKeywordSet[kw] = true
	}
	negativeKeywordSet = make(map[string]bool, len(negativeKeywords))
	for _, kw := range negativeKeywords {
		negativeKeywordSet[kw] = true
	}
}

// Weighted phrase patterns for more nuanced scoring.
type phraseWeight struct {
	phrase string
	weight float64
}

var phrasePatterns = []phraseWeight{
	// Negative modifiers
	{"not good", -1.5},
	{"not great", -1.5},
	{"not happy", -1.5},
	{"not helpful", -1.5},
	{"not satisfied", -1.5},
	{"no help", -1.5},
	{"could not", -1.0},
	{"did not", -1.0},
	// Positive intensifiers
	{"very happy", 1.5},
	{"very good", 1.5},
	{"very helpful", 1.5},
	{"really great", 1.5},
	{"really good", 1.5},
	{"highly recommend", 1.5},
	{"so happy", 1.5},
}

// phrasePrefixMap maps the first word of each phrase to the phrases starting
// with that word, enabling O(1) prefix lookup instead of scanning all phrases.
var phrasePrefixMap map[string][]phraseWeight

func init() {
	phrasePrefixMap = make(map[string][]phraseWeight)
	for _, pp := range phrasePatterns {
		firstWord := strings.SplitN(pp.phrase, " ", 2)[0]
		phrasePrefixMap[firstWord] = append(phrasePrefixMap[firstWord], pp)
	}
}

// sender is the shared CloudEvents sender, created once at startup.
var sender *ceutil.Sender

var version string

func main() {
	version = os.Getenv("VERSION")
	if version == "" {
		version = "v2"
	}

	sender = ceutil.NewSender()

	mux := http.NewServeMux()

	// Health endpoint.
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := fmt.Fprintf(w, `{"status":"healthy","version":"%s"}`, version); err != nil {
			return
		}
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := fmt.Fprintf(w, `{"status":"healthy","version":"%s"}`, version); err != nil {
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

		// Decode the incoming CloudEvent.
		inEvent, err := cloudevents.NewEventFromHTTPRequest(r)
		if err != nil {
			log.Printf("ERROR: failed to parse CloudEvent: %v", err)
			http.Error(w, "invalid CloudEvent", http.StatusBadRequest)
			return
		}

		if inEvent.Type() != "com.sentinelflow.interaction" {
			log.Printf("ignoring event type: %s", inEvent.Type())
			w.WriteHeader(http.StatusOK)
			return
		}

		if inEvent.Data() == nil {
			log.Printf("ERROR: event data is nil")
			http.Error(w, "event data is empty", http.StatusBadRequest)
			return
		}

		var interaction InteractionEvent
		if err := json.Unmarshal(inEvent.Data(), &interaction); err != nil {
			log.Printf("ERROR: failed to unmarshal interaction data: %v", err)
			http.Error(w, "invalid event data", http.StatusBadRequest)
			return
		}

		if interaction.CustomerID == "" || interaction.Message == "" {
			log.Printf("ERROR: missing required fields (customer_id or message)")
			http.Error(w, "missing required fields: customer_id and message", http.StatusBadRequest)
			return
		}

		// Simulate processing delay: v2 is faster at 5-30ms.
		delay := time.Duration(5+rand.Intn(26)) * time.Millisecond
		time.Sleep(delay)

		// Run improved sentiment analysis.
		sentiment, score, confidence := analyzeSentiment(interaction.Message)

		result := SentimentResult{
			InteractionID: interaction.InteractionID,
			CustomerID:    interaction.CustomerID,
			Channel:       interaction.Channel,
			Message:       interaction.Message,
			Sentiment:     sentiment,
			Score:         score,
			Confidence:    confidence,
			Version:       version,
			ProcessedAt:   time.Now().UTC().Format(time.RFC3339),
		}

		log.Printf("[%s] interaction=%s sentiment=%s score=%.3f confidence=%.3f delay=%v",
			version, interaction.InteractionID, sentiment, score, confidence, delay)

		// Forward the result as a new CloudEvent using the shared sender.
		if sender != nil {
			if err := sender.SendWithSubject(
				"com.sentinelflow.sentiment.result",
				fmt.Sprintf("sentiment-analyzer-%s", version),
				interaction.InteractionID,
				result,
			); err != nil {
				log.Printf("ERROR: failed to send event: %v", err)
				http.Error(w, "failed to forward event", http.StatusInternalServerError)
				return
			}
		}

		// Respond with the result.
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

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("sentiment-analyzer %s starting on port %s", version, port)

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
	log.Println("sentiment-v2 stopped")
}

// analyzeSentiment performs improved v2 sentiment analysis.
//
// Algorithm:
//  1. Check phrase patterns first (weighted matches).
//  2. Count individual keyword matches (weight 1.0 each).
//  3. Compute a raw score normalised into [-1, 1].
//  4. Derive confidence from keyword density (matched / total words).
func analyzeSentiment(message string) (label string, score float64, confidence float64) {
	lower := strings.ToLower(message)
	words := strings.Fields(lower)
	totalWords := len(words)
	if totalWords == 0 {
		return "neutral", 0.0, 0.5
	}

	var rawScore float64
	matchedTerms := 0

	// Phase 1: weighted phrase patterns using prefix map for O(1) first-word lookup.
	// Track matched phrases to avoid double-counting when the prefix word appears
	// multiple times in the message.
	matchedPhrases := make(map[string]bool)
	for _, word := range words {
		cleaned := strings.Trim(word, ".,!?;:'\"()-")
		if candidates, ok := phrasePrefixMap[cleaned]; ok {
			for _, pp := range candidates {
				if !matchedPhrases[pp.phrase] && strings.Contains(lower, pp.phrase) {
					rawScore += pp.weight
					matchedTerms++
					matchedPhrases[pp.phrase] = true
				}
			}
		}
	}

	// Phase 2: individual keyword matches (weight 1.0 each).
	for _, word := range words {
		// Strip basic punctuation from word edges.
		cleaned := strings.Trim(word, ".,!?;:'\"()-")
		if positiveKeywordSet[cleaned] {
			rawScore += 1.0
			matchedTerms++
		}
		if negativeKeywordSet[cleaned] {
			rawScore -= 1.0
			matchedTerms++
		}
	}

	// Normalise raw score into [-1, 1] using tanh for smooth clamping.
	score = math.Tanh(rawScore / 3.0)

	// Round to 3 decimal places for cleaner output.
	score = math.Round(score*1000) / 1000

	// Confidence: based on keyword density -- more matched terms relative to
	// message length means higher confidence.
	density := float64(matchedTerms) / float64(totalWords)
	// Scale density into a 0.4 - 0.99 confidence range.
	confidence = 0.4 + math.Min(density*1.5, 1.0)*0.59
	confidence = math.Round(confidence*1000) / 1000

	// Label.
	switch {
	case score > 0.1:
		label = "positive"
	case score < -0.1:
		label = "negative"
	default:
		label = "neutral"
	}

	return label, score, confidence
}

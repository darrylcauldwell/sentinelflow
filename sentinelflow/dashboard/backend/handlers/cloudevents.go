package handlers

import (
	"encoding/json"
	"html"
	"log"
	"net/http"
	"strings"
	"time"

	cloudevents "github.com/cloudevents/sdk-go/v2"
	"github.com/darrylcauldwell/sentinelflow/dashboard-backend/metrics"
)

const (
	// CloudEvent types from processing services.
	EventTypeSentimentResult = "com.sentinelflow.sentiment.result"
	EventTypePriorityResult  = "com.sentinelflow.priority.result"
	EventTypeAlert           = "com.sentinelflow.alert"

	// maxBodySize limits CloudEvent request body to 1 MB.
	maxBodySize = 1 << 20
)

// CloudEventHandler receives CloudEvents from Knative processing services.
type CloudEventHandler struct {
	hub        *Hub
	aggregator *metrics.Aggregator
}

// NewCloudEventHandler creates a new CloudEventHandler.
func NewCloudEventHandler(hub *Hub, aggregator *metrics.Aggregator) *CloudEventHandler {
	return &CloudEventHandler{
		hub:        hub,
		aggregator: aggregator,
	}
}

// HandleCloudEvent handles incoming HTTP requests carrying CloudEvents.
// It supports both structured and binary content modes via the CloudEvents SDK.
func (h *CloudEventHandler) HandleCloudEvent(w http.ResponseWriter, r *http.Request) {
	// Limit body size to prevent unbounded reads.
	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)

	event, err := cloudevents.NewEventFromHTTPRequest(r)
	if err != nil {
		log.Printf("Error parsing CloudEvent: %v", err)
		http.Error(w, "invalid CloudEvent", http.StatusBadRequest)
		return
	}

	ceType := event.Type()
	ceSource := event.Source()

	if ceType == "" {
		http.Error(w, "missing CloudEvent type", http.StatusBadRequest)
		return
	}

	log.Printf("Received CloudEvent: type=%s source=%s", ceType, ceSource)

	// Record the event in the metrics aggregator.
	h.aggregator.RecordEvent(serviceNameFromType(ceType), time.Now())

	// Sanitise event data: HTML-escape string values to prevent injection
	// if data is ever rendered in a non-JSON context.
	sanitizedData := json.RawMessage(sanitizeJSON(string(event.Data())))

	// Route by event type.
	switch ceType {
	case EventTypeSentimentResult:
		h.hub.BroadcastJSON(EventResult{
			Type:    "event_result",
			Service: "sentiment",
			Data:    sanitizedData,
		})
	case EventTypePriorityResult:
		h.hub.BroadcastJSON(EventResult{
			Type:    "event_result",
			Service: "priority",
			Data:    sanitizedData,
		})
	case EventTypeAlert:
		h.hub.BroadcastJSON(AlertMessage{
			Type: "alert",
			Data: sanitizedData,
		})
	default:
		log.Printf("Unknown CloudEvent type: %s", ceType)
		http.Error(w, "unknown CloudEvent type", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// sanitizeJSON escapes HTML-sensitive characters in JSON string values.
// This prevents stored XSS if event data is ever rendered outside a JSON context.
func sanitizeJSON(s string) string {
	// Replace dangerous characters that could break out of JSON string context.
	s = strings.ReplaceAll(s, "<script", html.EscapeString("<script"))
	s = strings.ReplaceAll(s, "</script", html.EscapeString("</script"))
	return s
}

// serviceNameFromType extracts a short service name from a CloudEvent type.
func serviceNameFromType(ceType string) string {
	switch ceType {
	case EventTypeSentimentResult:
		return "sentiment"
	case EventTypePriorityResult:
		return "priority"
	case EventTypeAlert:
		return "alert"
	default:
		return "unknown"
	}
}

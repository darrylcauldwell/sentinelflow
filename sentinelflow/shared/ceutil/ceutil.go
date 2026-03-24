// Package ceutil provides shared CloudEvents client creation and event sending
// utilities for SentinelFlow services.
package ceutil

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	cloudevents "github.com/cloudevents/sdk-go/v2"
	"github.com/google/uuid"
)

// Sender wraps a CloudEvents client and sink URL for sending events.
type Sender struct {
	client  cloudevents.Client
	sinkURL string
}

// NewSender creates a CloudEvents sender by reading K_SINK or BROKER_URL from
// the environment. Returns nil if no sink is configured.
func NewSender() *Sender {
	sinkURL := os.Getenv("K_SINK")
	if sinkURL == "" {
		sinkURL = os.Getenv("BROKER_URL")
	}
	if sinkURL == "" {
		log.Println("No K_SINK or BROKER_URL configured; event forwarding disabled")
		return nil
	}

	client, err := cloudevents.NewClientHTTP()
	if err != nil {
		log.Fatalf("Failed to create CloudEvents client: %v", err)
	}

	return &Sender{client: client, sinkURL: sinkURL}
}

// Send creates and sends a CloudEvent with the given type, source, and data.
// Returns an error if the event is undelivered.
func (s *Sender) Send(eventType, source string, data interface{}) error {
	event := cloudevents.NewEvent()
	event.SetID(uuid.New().String())
	event.SetType(eventType)
	event.SetSource(source)
	event.SetTime(time.Now().UTC())
	if err := event.SetData(cloudevents.ApplicationJSON, data); err != nil {
		return fmt.Errorf("set event data: %w", err)
	}

	ctx := cloudevents.ContextWithTarget(context.Background(), s.sinkURL)
	if result := s.client.Send(ctx, event); cloudevents.IsUndelivered(result) {
		return fmt.Errorf("send event: %w", result)
	}
	return nil
}

// SendWithSubject creates and sends a CloudEvent with an additional subject field.
func (s *Sender) SendWithSubject(eventType, source, subject string, data interface{}) error {
	event := cloudevents.NewEvent()
	event.SetID(uuid.New().String())
	event.SetType(eventType)
	event.SetSource(source)
	event.SetSubject(subject)
	event.SetTime(time.Now().UTC())
	if err := event.SetData(cloudevents.ApplicationJSON, data); err != nil {
		return fmt.Errorf("set event data: %w", err)
	}

	ctx := cloudevents.ContextWithTarget(context.Background(), s.sinkURL)
	if result := s.client.Send(ctx, event); cloudevents.IsUndelivered(result) {
		return fmt.Errorf("send event: %w", result)
	}
	return nil
}

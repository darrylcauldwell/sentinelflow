package metrics

import (
	"context"
	"log"
	"sync"
	"time"
)

const (
	// slidingWindowDuration defines the window over which throughput is measured.
	slidingWindowDuration = 10 * time.Second
	// broadcastInterval defines how often metrics are sent to clients.
	broadcastInterval = 1 * time.Second
	// ringCapacity is the maximum number of events in the ring buffer.
	ringCapacity = 4096
)

// Broadcaster is the interface for sending metrics updates. Avoids a circular
// dependency on the handlers package.
type Broadcaster interface {
	BroadcastJSON(v interface{})
}

// MetricsMessage is the structure sent to WebSocket clients.
type MetricsMessage struct {
	Type         string  `json:"type"`
	Throughput   float64 `json:"throughput"`
	AvgLatencyMs float64 `json:"avg_latency_ms"`
	TotalEvents  int64   `json:"total_events"`
}

// eventRecord captures the timestamp of a processed event.
type eventRecord struct {
	timestamp time.Time
	service   string
}

// ringBuffer is a fixed-capacity circular buffer for event records.
type ringBuffer struct {
	buf   [ringCapacity]eventRecord
	head  int // next write position
	count int // number of valid entries
}

func (rb *ringBuffer) push(e eventRecord) {
	rb.buf[rb.head] = e
	rb.head = (rb.head + 1) % ringCapacity
	if rb.count < ringCapacity {
		rb.count++
	}
}

// countInWindow returns the number of events within the given time window.
func (rb *ringBuffer) countInWindow(cutoff time.Time) int {
	n := 0
	for i := 0; i < rb.count; i++ {
		idx := (rb.head - rb.count + i + ringCapacity) % ringCapacity
		if !rb.buf[idx].timestamp.Before(cutoff) {
			n++
		}
	}
	return n
}

// pruneOlderThan removes events older than cutoff from the ring buffer.
func (rb *ringBuffer) pruneOlderThan(cutoff time.Time) {
	for rb.count > 0 {
		// Oldest entry is at (head - count) mod capacity.
		oldest := (rb.head - rb.count + ringCapacity) % ringCapacity
		if rb.buf[oldest].timestamp.Before(cutoff) {
			rb.count--
		} else {
			break
		}
	}
}

// Aggregator is a thread-safe metrics aggregator that tracks event throughput,
// latency, and per-service counts.
type Aggregator struct {
	hub Broadcaster

	mu          sync.RWMutex
	totalEvents int64
	perService  map[string]int64
	events      ringBuffer

	// Latency tracking.
	latencySum   float64
	latencyCount int64
}

// NewAggregator creates a new Aggregator.
func NewAggregator(hub Broadcaster) *Aggregator {
	return &Aggregator{
		hub:        hub,
		perService: make(map[string]int64),
	}
}

// RecordEvent records that an event was processed by the given service.
func (a *Aggregator) RecordEvent(service string, timestamp time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.totalEvents++
	a.perService[service]++
	a.events.push(eventRecord{
		timestamp: timestamp,
		service:   service,
	})
}

// RecordLatency records a processing latency measurement in milliseconds.
func (a *Aggregator) RecordLatency(ms float64) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.latencySum += ms
	a.latencyCount++
}

// Start begins the periodic metrics broadcast loop. It runs until the context
// is cancelled.
func (a *Aggregator) Start(ctx context.Context) {
	log.Println("Metrics aggregator started")
	ticker := time.NewTicker(broadcastInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Metrics aggregator stopped")
			return
		case <-ticker.C:
			a.broadcastMetrics()
		}
	}
}

// broadcastMetrics computes current metrics and sends them to all clients.
func (a *Aggregator) broadcastMetrics() {
	a.mu.Lock()

	now := time.Now()
	cutoff := now.Add(-slidingWindowDuration)

	// Prune old events outside the sliding window.
	a.events.pruneOlderThan(cutoff)

	// Calculate throughput as events per second over the sliding window.
	var throughput float64
	windowCount := a.events.count
	if windowCount > 0 {
		windowSeconds := slidingWindowDuration.Seconds()
		throughput = float64(windowCount) / windowSeconds
	}

	// Calculate average latency.
	var avgLatencyMs float64
	if a.latencyCount > 0 {
		avgLatencyMs = a.latencySum / float64(a.latencyCount)
	}

	totalEvents := a.totalEvents

	a.mu.Unlock() // Release lock BEFORE broadcast

	// Build and broadcast message outside lock.
	msg := MetricsMessage{
		Type:         "metrics",
		Throughput:   throughput,
		AvgLatencyMs: avgLatencyMs,
		TotalEvents:  totalEvents,
	}

	a.hub.BroadcastJSON(msg)
}

// GetTotalEvents returns the total number of events processed.
func (a *Aggregator) GetTotalEvents() int64 {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.totalEvents
}

// GetPerServiceCounts returns a copy of the per-service event counts.
func (a *Aggregator) GetPerServiceCounts() map[string]int64 {
	a.mu.RLock()
	defer a.mu.RUnlock()

	result := make(map[string]int64, len(a.perService))
	for k, v := range a.perService {
		result[k] = v
	}
	return result
}

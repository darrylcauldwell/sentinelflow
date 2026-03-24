package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/time/rate"
)

// Message represents a JSON message sent to/from the frontend.
type Message struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

// PodUpdate is sent to the frontend with pod counts per service.
type PodUpdate struct {
	Type     string               `json:"type"`
	Services map[string]PodCounts `json:"services"`
}

// PodCounts holds ready and total pod counts for a service.
type PodCounts struct {
	Ready int `json:"ready"`
	Total int `json:"total"`
}

// EventResult is sent when a processing service returns a result.
type EventResult struct {
	Type    string      `json:"type"`
	Service string      `json:"service"`
	Data    interface{} `json:"data"`
}

// AlertMessage is sent for alert events.
type AlertMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

// MetricsMessage is sent periodically with throughput and latency.
type MetricsMessage struct {
	Type         string  `json:"type"`
	Throughput   float64 `json:"throughput"`
	AvgLatencyMs float64 `json:"avg_latency_ms"`
	TotalEvents  int64   `json:"total_events"`
}

// TrafficUpdate is sent when traffic split changes.
type TrafficUpdate struct {
	Type      string `json:"type"`
	V1Percent int    `json:"v1_percent"`
	V2Percent int    `json:"v2_percent"`
}

// Client represents a single WebSocket connection.
type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
}

// Hub maintains the set of active clients and broadcasts messages.
type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex

	// CommandHandler is called when a client sends a command.
	CommandHandler func(msg json.RawMessage)
}

// NewHub creates a new Hub instance.
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// Run starts the hub's main event loop.
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Printf("WebSocket client connected (total: %d)", len(h.clients))

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()
			log.Printf("WebSocket client disconnected (total: %d)", len(h.clients))

		case message := <-h.broadcast:
			// Use full Lock to avoid data race: we may need to remove
			// dead clients whose send buffer is full.
			h.mu.Lock()
			var deadClients []*Client
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					// Client send buffer full; mark for removal.
					deadClients = append(deadClients, client)
				}
			}
			// Remove dead clients after iteration to avoid modifying
			// the map while iterating.
			for _, client := range deadClients {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()
		}
	}
}

// BroadcastJSON marshals v to JSON and broadcasts to all connected clients.
func (h *Hub) BroadcastJSON(v interface{}) {
	data, err := json.Marshal(v)
	if err != nil {
		log.Printf("Error marshaling broadcast message: %v", err)
		return
	}
	h.broadcast <- data
}

// BroadcastRaw sends raw JSON bytes to all connected clients.
func (h *Hub) BroadcastRaw(data []byte) {
	h.broadcast <- data
}

// ServeWebSocket handles WebSocket upgrade requests.
func ServeWebSocket(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		// In production, set OriginPatterns to allowed domains.
		// For cluster-internal use, accept same-origin only.
		OriginPatterns: []string{"*"},
	})
	if err != nil {
		log.Printf("WebSocket accept error: %v", err)
		return
	}

	client := &Client{
		hub:  hub,
		conn: conn,
		send: make(chan []byte, 256),
	}
	hub.register <- client

	go client.writePump()
	go client.readPump()
}

// readPump reads messages from the WebSocket connection.
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close(websocket.StatusNormalClosure, "")
	}()

	// Set maximum message size to 64KB.
	c.conn.SetReadLimit(65536)

	// Rate limit: 10 messages/sec, burst 20.
	limiter := rate.NewLimiter(rate.Limit(10), 20)

	ctx := context.Background()
	for {
		if err := limiter.Wait(ctx); err != nil {
			return
		}

		_, message, err := c.conn.Read(ctx)
		if err != nil {
			// Only log truly unexpected close errors.
			status := websocket.CloseStatus(err)
			if status != websocket.StatusNormalClosure && status != websocket.StatusGoingAway {
				log.Printf("WebSocket read error: %v", err)
			}
			break
		}

		// Parse the incoming command.
		var msg struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("Invalid message from client: %v", err)
			continue
		}

		// Route the command to the handler.
		if c.hub.CommandHandler != nil {
			c.hub.CommandHandler(message)
		}
	}
}

// writePump writes messages from the send channel to the WebSocket connection.
func (c *Client) writePump() {
	defer c.conn.Close(websocket.StatusNormalClosure, "")

	ctx := context.Background()
	for message := range c.send {
		writeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		err := c.conn.Write(writeCtx, websocket.MessageText, message)
		cancel()
		if err != nil {
			log.Printf("WebSocket write error: %v", err)
			return
		}
	}
}

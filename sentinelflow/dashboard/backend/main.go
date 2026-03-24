package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/darrylcauldwell/sentinelflow/dashboard-backend/handlers"
	"github.com/darrylcauldwell/sentinelflow/dashboard-backend/metrics"
	"github.com/darrylcauldwell/sentinelflow/dashboard-backend/watcher"
)

// loggingMiddleware logs each incoming HTTP request with method, path,
// status code, and duration.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, sw.status, time.Since(start))
	})
}

// statusWriter wraps http.ResponseWriter to capture the status code.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (sw *statusWriter) WriteHeader(code int) {
	sw.status = code
	sw.ResponseWriter.WriteHeader(code)
}

func main() {
	// Initialize core components.
	hub := handlers.NewHub()
	aggregator := metrics.NewAggregator(hub)

	// Wire up the command handler so WebSocket commands from the frontend
	// are routed to the appropriate action (set_rate, set_traffic).
	hub.CommandHandler = handlers.CommandRouter(hub)

	// Start the WebSocket hub.
	go hub.Run()

	// Start the metrics aggregator (broadcasts every 1s).
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go aggregator.Start(ctx)

	// Start the Kubernetes pod watcher.
	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		namespace = "sentinelflow"
	}
	podWatcher, err := watcher.NewPodWatcher(namespace, hub)
	if err != nil {
		log.Printf("WARNING: Failed to initialize pod watcher: %v", err)
		log.Println("Pod status updates will be unavailable (not running in-cluster or KUBECONFIG not set)")
	} else {
		go podWatcher.Start(ctx)
	}

	// Set up HTTP routes.
	mux := http.NewServeMux()

	// GET /ws - WebSocket upgrade.
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handlers.ServeWebSocket(hub, w, r)
	})

	// POST / - CloudEvent receiver (results from sentiment, priority, alert services).
	ceHandler := handlers.NewCloudEventHandler(hub, aggregator)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			ceHandler.HandleCloudEvent(w, r)
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == "/" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write([]byte(`{"status":"ok","service":"dashboard-backend"}`)); err != nil {
				log.Printf("ERROR: failed to write response: %v", err)
			}
			return
		}
		http.NotFound(w, r)
	})

	// GET /health - health check.
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"status":"healthy"}`)); err != nil {
			log.Printf("ERROR: failed to write response: %v", err)
		}
	})

	// GET /api/sbom - SBOM data.
	mux.HandleFunc("/api/sbom", handlers.HandleSBOM)

	// Determine listen address.
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           loggingMiddleware(mux),
		ReadTimeout:       15 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MB
	}

	// Start server in a goroutine.
	go func() {
		log.Printf("Dashboard backend starting on %s", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Cancel background goroutines.
	cancel()

	// Give outstanding requests 10 seconds to complete.
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited cleanly")
}

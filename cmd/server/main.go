package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"plivo-pubsub/internal/middleware"
	"plivo-pubsub/internal/websocket"
	httphandler "plivo-pubsub/internal/http"
	"plivo-pubsub/pkg/pubsub"
	"syscall"
	"time"
)

func main() {
	var (
		addr = flag.String("addr", "", "HTTP service address (defaults to :PORT or :8080)")
		wsPath = flag.String("ws-path", "/ws", "WebSocket endpoint path")
		apiKey = flag.String("api-key", "", "API key for authentication (optional)")
	)
	flag.Parse()

	// Get the port from environment variable (for Render deployment)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Fallback for local development
	}

	// Use command line addr if provided, otherwise use PORT from environment
	listenAddr := *addr
	if listenAddr == "" {
		listenAddr = ":" + port
	}

	log.Printf("Starting PubSub server on %s", listenAddr)
	if *apiKey != "" {
		log.Printf("Authentication enabled with API key")
	} else {
		log.Printf("Authentication disabled")
	}

	// Create pub/sub system
	ps := pubsub.NewPubSub()

	// Create auth configuration
	authConfig := middleware.NewAuthConfig(*apiKey)

	// Create WebSocket hub
	hub := websocket.NewHub(ps, authConfig)

	// Create HTTP handler
	httpHandler := httphandler.NewHandler(ps)

	// Setup routes
	router := httpHandler.SetupRoutes()
	
	// Apply authentication middleware to all routes if enabled
	if authConfig.Enabled {
		router.Use(authConfig.APIKeyMiddleware)
	}
	
	router.HandleFunc(*wsPath, hub.HandleWebSocket)

	// Enable CORS for all routes
	router.Use(corsMiddleware)

	// Create server
	server := &http.Server{
		Addr:         listenAddr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start background services
	go hub.Run(ctx)
	go ps.Cleanup(ctx)

	// Start server in a goroutine
	go func() {
		log.Printf("Server listening on %s", listenAddr)
		
		// For local development, show localhost URLs
		if port == "8080" || listenAddr == ":8080" {
			log.Printf("WebSocket endpoint: ws://localhost%s%s", listenAddr, *wsPath)
			log.Printf("REST API: http://localhost%s", listenAddr)
		} else {
			log.Printf("WebSocket endpoint: %s", *wsPath)
			log.Printf("REST API endpoints available")
		}
		
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Cancel context to stop background services
	cancel()

	// Shutdown pub/sub system
	ps.Shutdown()

	// Shutdown HTTP server with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server gracefully stopped")
}

// corsMiddleware adds CORS headers to all responses
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

package main

import (
	"log"
	"net/http"
	"os"

	"github.com/poker-hand-evaluator/backend/api"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	handler := api.NewHandler()

	mux := http.NewServeMux()

	// REST API routes
	mux.HandleFunc("POST /api/evaluate", handler.HandleEvaluate)
	mux.HandleFunc("POST /api/compare", handler.HandleCompare)
	mux.HandleFunc("POST /api/simulate", handler.HandleSimulate)
	mux.HandleFunc("GET /health", handler.HandleHealth)

	// Wrap with CORS middleware for cross-origin requests (development)
	corsHandler := corsMiddleware(mux)

	log.Printf("Texas Hold'em Poker API server starting on port %s", port)
	log.Printf("Endpoints:")
	log.Printf("  POST /api/evaluate  - Evaluate best hand")
	log.Printf("  POST /api/compare   - Compare two hands")
	log.Printf("  POST /api/simulate  - Monte Carlo simulation")
	log.Printf("  GET  /health        - Health check")

	if err := http.ListenAndServe(":"+port, corsHandler); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// corsMiddleware adds CORS headers to allow cross-origin requests from the frontend.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// Handle CORS preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Package main is the entry point for the Brevity redirect service.
// It wires together configuration, the HTTP handler, and the HTTP server.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/MarkShumway/brevity/redirect-go/internal"
)

// main initializes the redirect handler from environment variables and starts
// the HTTP server on port 8080. It exits on any fatal initialization error.
func main() {
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "localhost:6379"
	}

	postgresURL := os.Getenv("POSTGRES_URL")
	if postgresURL == "" {
		postgresURL = "postgres://brevity:brevity@localhost:5432/brevity"
	}

	h, err := internal.NewHandler(redisURL, postgresURL)
	if err != nil {
		log.Fatalf("failed to initialize handler: %v", err)
	}
	defer h.Close()

	http.HandleFunc("/health", h.Health)
	http.HandleFunc("/", h.Redirect)

	log.Println("brevity redirect service starting on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

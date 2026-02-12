package main

import (
	"log"
	"net/http"

	"github.com/yourusername/football-stats-qa/backend/internal/handlers"
	"github.com/yourusername/football-stats-qa/backend/internal/llm"
)

func main() {
	// Setup mux to match incoming HTTP requests
	// It routes them to the correct handler based on path
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		// set an http status code
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	// Create concrete LLM implementation
	llmClient := &llm.MockClient{}

	// Test QueryHandler with injected llmClient
	mux.HandleFunc("/query", handlers.QueryHandler(llmClient))

	// Check if server is running ok
	log.Println("Server running on :8080")
	// Start the http server, listen on port 8080 and use the mux to route requests
	log.Fatal(http.ListenAndServe(":8080", mux))
}

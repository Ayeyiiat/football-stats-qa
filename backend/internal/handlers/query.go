package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/yourusername/football-stats-qa/backend/internal/llm"
)

type QueryRequest struct {
	Question string `json:"question"`
}

type QueryResponse struct {
	Message  string         `json:"message"`
	StatType string         `json:"stat"`
	Season   string         `json:"season"`
	Values   map[string]int `json:"values"`
	Source   string         `json:"source"`
}

// QueryHandler returns an http.HandlerFunc.
// - We pass in an LLM client once
// - The returned function handles HTTP requests
func QueryHandler(llmClient llm.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Ensure the request is a post method
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed, only POST method", http.StatusBadRequest)
			return
		}

		// Decode request to json
		var request QueryRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "Error decoding request (must be json)", http.StatusBadRequest)
			return
		}

		// Use llm client to parse question as the intent
		intent, err := llmClient.ParseQuery(request.Question)
		if err != nil {
			http.Error(w, "LLM failed to parse your question", http.StatusInternalServerError)
			return
		}
		log.Printf("Parsed intent: %+v", intent)

		// Setup mock response
		response := QueryResponse{
			Message:  "Bukayo Saka has scored more goals than Bryan Mbeumo this season.",
			StatType: intent.StatType,
			Season:   intent.Season,
			Values: map[string]int{
				"Bukayo Saka":  14,
				"Bryan Mbeumo": 9,
			},
			Source: "mock data",
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}

package llm

// Client provides flexibility without touching handlers in the future
type Client interface {
	ParseQuery(question string) (*QueryIntent, error)
}

// QueryIntent is essentially the contract between:
// the LLM and Go backend
// the backend and future stat providers (APIs)
type QueryIntent struct {
	Players     []string `json:"players"`
	StatType    string   `json:"stat"`
	Competition string   `json:"competition"`
	Season      string   `json:"season"`
}

// MockClient is a fake LLM implementation that pretends to "understand" football questions without
// calling any external API.
type MockClient struct {
}

// Ensure MockClient implements the client interface
var _ Client = (*MockClient)(nil)

// ParseQuery takes a natural-language question from the user
// and returns structured intent.
//
// IMPORTANT RULE:
// - This function must NEVER return stats or numbers
// - It only extracts meaning (players, stat, competition, season)
func (m *MockClient) ParseQuery(question string) (*QueryIntent, error) {
	// Simulate what a real LLM will output
	// after parsing the user's question.
	return &QueryIntent{
		Players:     []string{"Bukayo Saka", "Bryan Mbeumo"},
		StatType:    "goals",
		Competition: "EPL",
		Season:      "2024/25",
	}, nil
}

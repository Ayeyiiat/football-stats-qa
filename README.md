# Football Stats Q&A

A Go backend API that allows users to ask natural language questions about football (soccer) statistics and receive structured answers.

## Overview

This project demonstrates a clean architecture for building an LLM-powered Q&A system. It uses a mock LLM client that can be easily swapped with a real LLM provider (OpenAI, Anthropic, etc.) for production use.

## Features

- RESTful API endpoint for querying football statistics
- Natural language processing to extract intent from user questions
- Clean separation between handlers and LLM implementation
- Mock data response for testing without external dependencies
- Extensible design for adding real stat providers

## Quick Start

```bash
# Navigate to backend directory
cd backend

# Run the server
go run cmd/api/main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Health Check

```
GET /health
```

Returns `ok` if the server is running.

### Query Statistics

```
POST /query
Content-Type: application/json

{
  "question": "Who has scored more goals this season: Bukayo Saka or Bryan Mbeumo?"
}
```

**Response:**

```json
{
  "message": "Bukayo Saka has scored more goals than Bryan Mbeumo this season.",
  "stat": "goals",
  "season": "2024/25",
  "values": {
    "Bukayo Saka": 14,
    "Bryan Mbeumo": 9
  },
  "source": "mock data"
}
```

## Project Structure

```
backend/
├── cmd/api/
│   └── main.go           # Application entry point
└── internal/
    ├── handlers/
    │   └── query.go      # HTTP request handlers
    └── llm/
        └── client.go     # LLM client interface & mock implementation
```

## Extending the Project

### Adding a Real LLM

Replace the mock client in `main.go` with a real LLM implementation:

```go
llmClient := &llm.OpenAIClient{APIKey: "your-key"}
```

### Adding Real Data Sources

The `QueryIntent` struct defines the contract for stat providers. Implement a stat provider that fetches real data based on the extracted intent.

## Tech Stack

- Go 1.25+
- Standard library HTTP server (no external frameworks)

---

## Connecting to GitHub and Pushing

1. **Initialize git and create initial commit:**

```bash
git init
git add .
git commit -m "Initial commit: Football Stats Q&A API"
```

2. **Create a new GitHub repository:**

```bash
# Option 1: Using gh CLI
gh repo create football-stats-qa --public --source=. --push

# Option 2: Create manually on GitHub, then:
git remote add origin https://github.com/YOUR_USERNAME/football-stats-qa.git
git branch -M main
git push -u origin main
```

3. **Update import paths (optional):**

If you want to use your own GitHub path in imports, update `backend/go.mod`:

```bash
cd backend
go mod edit -module github.com/YOUR_USERNAME/football-stats-qa/backend
```

Then update the import in `cmd/api/main.go` and `internal/handlers/query.go` to match.

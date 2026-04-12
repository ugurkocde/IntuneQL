package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client communicates with a local Ollama instance for AI query generation.
type Client struct {
	Endpoint string // Ollama API endpoint (default "http://localhost:11434")
	Model    string // Ollama model name (default "llama3.2")
	Timeout  int    // Request timeout in seconds (default 60)
}

// GenerateRequest is the request body for Ollama's /api/generate endpoint.
type GenerateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	System string `json:"system"`
	Stream bool   `json:"stream"` // always false -- wait for full response
	Format string `json:"format"` // "json" -- force JSON output
}

// GenerateResponse is the response body from Ollama's /api/generate endpoint.
type GenerateResponse struct {
	Response string `json:"response"` // the generated text (JSON query state)
	Done     bool   `json:"done"`
}

// NewClient creates an Ollama client with the given endpoint and model.
// If endpoint is empty, defaults to "http://localhost:11434".
// If model is empty, defaults to "llama3.2".
func NewClient(endpoint, model string) *Client {
	if endpoint == "" {
		endpoint = "http://localhost:11434"
	}
	if model == "" {
		model = "llama3.2"
	}
	return &Client{
		Endpoint: endpoint,
		Model:    model,
		Timeout:  60,
	}
}

// IsAvailable pings GET /api/tags to check if Ollama is running.
func (c *Client) IsAvailable() bool {
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(c.Endpoint + "/api/tags")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// GenerateQuery sends a system prompt and user prompt to Ollama
// and returns the raw response text. Uses Stream=false for a single
// complete response. Timeout is configurable (default 60s).
func (c *Client) GenerateQuery(systemPrompt, userPrompt string) (string, error) {
	reqBody := GenerateRequest{
		Model:  c.Model,
		Prompt: userPrompt,
		System: systemPrompt,
		Stream: false,
		Format: "json",
	}

	data, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 60
	}

	client := &http.Client{Timeout: time.Duration(timeout) * time.Second}
	resp, err := client.Post(c.Endpoint+"/api/generate", "application/json", bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("ollama request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read ollama response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ollama returned status %d: %s", resp.StatusCode, truncateBody(body))
	}

	var genResp GenerateResponse
	if err := json.Unmarshal(body, &genResp); err != nil {
		return "", fmt.Errorf("failed to parse ollama response: %w", err)
	}

	return genResp.Response, nil
}

// truncateBody shortens a response body for error messages.
func truncateBody(body []byte) string {
	s := string(body)
	if len(s) > 300 {
		return s[:300] + "..."
	}
	return s
}

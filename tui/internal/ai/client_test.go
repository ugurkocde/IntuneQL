package ai

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// NewClient
// ---------------------------------------------------------------------------

func TestNewClient_DefaultEndpoint(t *testing.T) {
	c := NewClient("", "some-model")
	if c.Endpoint != "http://localhost:11434" {
		t.Errorf("expected default endpoint, got %q", c.Endpoint)
	}
}

func TestNewClient_DefaultModel(t *testing.T) {
	c := NewClient("http://example.com", "")
	if c.Model != "llama3.2" {
		t.Errorf("expected default model, got %q", c.Model)
	}
}

func TestNewClient_CustomValues(t *testing.T) {
	c := NewClient("http://custom:9999", "mistral")
	if c.Endpoint != "http://custom:9999" {
		t.Errorf("expected custom endpoint, got %q", c.Endpoint)
	}
	if c.Model != "mistral" {
		t.Errorf("expected custom model, got %q", c.Model)
	}
}

func TestNewClient_TimeoutDefault(t *testing.T) {
	c := NewClient("", "")
	if c.Timeout != 60 {
		t.Errorf("expected timeout 60, got %d", c.Timeout)
	}
}

// ---------------------------------------------------------------------------
// IsAvailable
// ---------------------------------------------------------------------------

func TestIsAvailable_Returns200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := &Client{Endpoint: srv.URL}
	if !c.IsAvailable() {
		t.Errorf("expected IsAvailable to return true for 200")
	}
}

func TestIsAvailable_Returns500(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := &Client{Endpoint: srv.URL}
	if c.IsAvailable() {
		t.Errorf("expected IsAvailable to return false for 500")
	}
}

func TestIsAvailable_UnreachableEndpoint(t *testing.T) {
	c := &Client{Endpoint: "http://127.0.0.1:1"}
	if c.IsAvailable() {
		t.Errorf("expected IsAvailable to return false for unreachable endpoint")
	}
}

// ---------------------------------------------------------------------------
// GenerateQuery
// ---------------------------------------------------------------------------

func TestGenerateQuery_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/generate" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		resp := GenerateResponse{Response: "test output", Done: true}
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	c := &Client{Endpoint: srv.URL, Model: "llama3.2", Timeout: 10}
	result, err := c.GenerateQuery("system prompt", "user prompt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "test output" {
		t.Errorf("expected %q, got %q", "test output", result)
	}
}

func TestGenerateQuery_RequestBody(t *testing.T) {
	var captured GenerateRequest

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("failed to read request body: %v", err)
		}
		if err := json.Unmarshal(body, &captured); err != nil {
			t.Fatalf("failed to parse request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(GenerateResponse{Response: "ok", Done: true})
	}))
	defer srv.Close()

	c := &Client{Endpoint: srv.URL, Model: "test-model", Timeout: 10}
	_, err := c.GenerateQuery("sys", "usr")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if captured.Model != "test-model" {
		t.Errorf("expected model %q, got %q", "test-model", captured.Model)
	}
	if captured.Prompt != "usr" {
		t.Errorf("expected prompt %q, got %q", "usr", captured.Prompt)
	}
	if captured.System != "sys" {
		t.Errorf("expected system %q, got %q", "sys", captured.System)
	}
	if captured.Stream != false {
		t.Errorf("expected stream false, got true")
	}
	if captured.Format != "json" {
		t.Errorf("expected format %q, got %q", "json", captured.Format)
	}
}

func TestGenerateQuery_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("internal error"))
	}))
	defer srv.Close()

	c := &Client{Endpoint: srv.URL, Model: "llama3.2", Timeout: 10}
	_, err := c.GenerateQuery("sys", "usr")
	if err == nil {
		t.Fatalf("expected error for 500 response")
	}
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("expected error to contain '500', got %q", err.Error())
	}
}

func TestGenerateQuery_MalformedJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("{not valid json"))
	}))
	defer srv.Close()

	c := &Client{Endpoint: srv.URL, Model: "llama3.2", Timeout: 10}
	_, err := c.GenerateQuery("sys", "usr")
	if err == nil {
		t.Fatalf("expected error for malformed JSON")
	}
	if !strings.Contains(err.Error(), "failed to parse") {
		t.Errorf("expected error to contain 'failed to parse', got %q", err.Error())
	}
}

// ---------------------------------------------------------------------------
// truncateBody
// ---------------------------------------------------------------------------

func TestTruncateBody_UnderLimit(t *testing.T) {
	input := "short body"
	result := truncateBody([]byte(input))
	if result != input {
		t.Errorf("expected %q, got %q", input, result)
	}
}

func TestTruncateBody_Exactly300(t *testing.T) {
	input := strings.Repeat("x", 300)
	result := truncateBody([]byte(input))
	if result != input {
		t.Errorf("expected unchanged 300-char string, got length %d", len(result))
	}
}

func TestTruncateBody_Over300(t *testing.T) {
	input := strings.Repeat("x", 301)
	result := truncateBody([]byte(input))
	expected := strings.Repeat("x", 300) + "..."
	if result != expected {
		t.Errorf("expected 300 chars + '...', got length %d", len(result))
	}
}

func TestTruncateBody_Empty(t *testing.T) {
	result := truncateBody([]byte(""))
	if result != "" {
		t.Errorf("expected empty string, got %q", result)
	}
}

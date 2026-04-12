package graph

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// setupAuthTestDir overrides the auth state directory with a temp dir for the
// duration of the test and restores the original value on cleanup.
func setupAuthTestDir(t *testing.T) {
	t.Helper()
	old := authDirOverride
	authDirOverride = t.TempDir()
	t.Cleanup(func() { authDirOverride = old })
}

// ---------------------------------------------------------------------------
// ExecuteQuery
// ---------------------------------------------------------------------------

func TestExecuteQuery_Success(t *testing.T) {
	want := `{"value":[{"id":"1"}]}`
	var gotMethod, gotAuth, gotCT, gotCL string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotAuth = r.Header.Get("Authorization")
		gotCT = r.Header.Get("Content-Type")
		gotCL = r.Header.Get("ConsistencyLevel")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(want))
	}))
	defer srv.Close()

	body, err := ExecuteQuery("test-token", srv.URL+"/test")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if string(body) != want {
		t.Errorf("body = %q, want %q", string(body), want)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotAuth != "Bearer test-token" {
		t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer test-token")
	}
	if gotCT != "application/json" {
		t.Errorf("Content-Type = %q, want %q", gotCT, "application/json")
	}
	if gotCL != "eventual" {
		t.Errorf("ConsistencyLevel = %q, want %q", gotCL, "eventual")
	}
}

func TestExecuteQuery_400(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"bad request"}`))
	}))
	defer srv.Close()

	_, err := ExecuteQuery("tok", srv.URL+"/test")
	if err == nil {
		t.Fatalf("expected error for 400 response")
	}
	if !strings.Contains(err.Error(), "400") {
		t.Errorf("error %q should contain '400'", err.Error())
	}
}

func TestExecuteQuery_500(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`internal server error`))
	}))
	defer srv.Close()

	_, err := ExecuteQuery("tok", srv.URL+"/test")
	if err == nil {
		t.Fatalf("expected error for 500 response")
	}
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("error %q should contain '500'", err.Error())
	}
}

// ---------------------------------------------------------------------------
// ExecutePostQuery
// ---------------------------------------------------------------------------

func TestExecutePostQuery_Success(t *testing.T) {
	reqBody := []byte(`{"filter":"os eq 'Windows'"}`)
	want := `{"value":[]}`
	var gotMethod string
	var gotBody []byte

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		var err error
		gotBody, err = io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("failed to read request body: %v", err)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(want))
	}))
	defer srv.Close()

	resp, err := ExecutePostQuery("post-token", srv.URL+"/test", reqBody)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if string(resp) != want {
		t.Errorf("response = %q, want %q", string(resp), want)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if string(gotBody) != string(reqBody) {
		t.Errorf("request body = %q, want %q", string(gotBody), string(reqBody))
	}
}

func TestExecutePostQuery_403(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"forbidden"}`))
	}))
	defer srv.Close()

	_, err := ExecutePostQuery("tok", srv.URL+"/test", []byte(`{}`))
	if err == nil {
		t.Fatalf("expected error for 403 response")
	}
	if !strings.Contains(err.Error(), "403") {
		t.Errorf("error %q should contain '403'", err.Error())
	}
}

// ---------------------------------------------------------------------------
// truncateError
// ---------------------------------------------------------------------------

func TestTruncateError_Short(t *testing.T) {
	input := "short message"
	got := truncateError([]byte(input))
	if got != input {
		t.Errorf("truncateError(%q) = %q, want %q", input, got, input)
	}
}

func TestTruncateError_Exactly500(t *testing.T) {
	input := strings.Repeat("x", 500)
	got := truncateError([]byte(input))
	if got != input {
		t.Errorf("truncateError with 500 chars should return as-is, got len %d", len(got))
	}
}

func TestTruncateError_Over500(t *testing.T) {
	input := strings.Repeat("y", 501)
	got := truncateError([]byte(input))
	want := strings.Repeat("y", 500) + "..."
	if got != want {
		t.Errorf("truncateError with 501 chars: got len %d, want len %d", len(got), len(want))
	}
}

func TestTruncateError_Empty(t *testing.T) {
	got := truncateError([]byte(""))
	if got != "" {
		t.Errorf("truncateError empty: got %q, want %q", got, "")
	}
}

// ---------------------------------------------------------------------------
// saveAuthState / LoadAuthState roundtrip
// ---------------------------------------------------------------------------

func TestAuthState_SaveAndLoad(t *testing.T) {
	setupAuthTestDir(t)

	expires := time.Now().Add(30 * time.Minute).Truncate(time.Millisecond)
	original := &AuthState{
		Token:       "my-token",
		ExpiresAt:   expires,
		Scopes:      []string{"DeviceManagementManagedDevices.Read.All"},
		TenantID:    "tenant-123",
		UserUPN:     "admin@contoso.com",
		IsConnected: true,
		AuthMethod:  "msgraph",
	}

	if err := saveAuthState(original); err != nil {
		t.Fatalf("saveAuthState failed: %v", err)
	}

	loaded := LoadAuthState()
	if loaded == nil {
		t.Fatalf("LoadAuthState returned nil")
	}

	if loaded.Token != original.Token {
		t.Errorf("Token = %q, want %q", loaded.Token, original.Token)
	}
	if loaded.TenantID != original.TenantID {
		t.Errorf("TenantID = %q, want %q", loaded.TenantID, original.TenantID)
	}
	if loaded.UserUPN != original.UserUPN {
		t.Errorf("UserUPN = %q, want %q", loaded.UserUPN, original.UserUPN)
	}
	if loaded.AuthMethod != original.AuthMethod {
		t.Errorf("AuthMethod = %q, want %q", loaded.AuthMethod, original.AuthMethod)
	}
	if loaded.IsConnected != original.IsConnected {
		t.Errorf("IsConnected = %v, want %v", loaded.IsConnected, original.IsConnected)
	}
	if len(loaded.Scopes) != len(original.Scopes) {
		t.Fatalf("Scopes length = %d, want %d", len(loaded.Scopes), len(original.Scopes))
	}
	for i, s := range loaded.Scopes {
		if s != original.Scopes[i] {
			t.Errorf("Scopes[%d] = %q, want %q", i, s, original.Scopes[i])
		}
	}
	if !loaded.ExpiresAt.Equal(original.ExpiresAt) {
		t.Errorf("ExpiresAt = %v, want %v", loaded.ExpiresAt, original.ExpiresAt)
	}
}

func TestLoadAuthState_NoFile(t *testing.T) {
	setupAuthTestDir(t)

	loaded := LoadAuthState()
	if loaded != nil {
		t.Errorf("LoadAuthState should return nil when no file exists, got %+v", loaded)
	}
}

func TestLoadAuthState_ExpiredToken(t *testing.T) {
	setupAuthTestDir(t)

	expired := &AuthState{
		Token:       "expired-token",
		ExpiresAt:   time.Now().Add(-10 * time.Minute),
		Scopes:      []string{"scope1"},
		TenantID:    "tenant-abc",
		UserUPN:     "user@contoso.com",
		IsConnected: true,
		AuthMethod:  "msgraph",
	}

	if err := saveAuthState(expired); err != nil {
		t.Fatalf("saveAuthState failed: %v", err)
	}

	loaded := LoadAuthState()
	if loaded == nil {
		t.Fatalf("LoadAuthState returned nil for expired token, expected state with IsConnected=false")
	}
	if loaded.IsConnected {
		t.Errorf("IsConnected = true, want false for expired token")
	}
	if loaded.Token != "" {
		t.Errorf("Token = %q, want empty string for expired token", loaded.Token)
	}
}

func TestLoadAuthState_CorruptedJSON(t *testing.T) {
	setupAuthTestDir(t)

	path := filepath.Join(authDirOverride, "token.json")
	if err := os.WriteFile(path, []byte(`{not valid json`), 0o600); err != nil {
		t.Fatalf("failed to write corrupted file: %v", err)
	}

	loaded := LoadAuthState()
	if loaded != nil {
		t.Errorf("LoadAuthState should return nil on corrupted JSON, got %+v", loaded)
	}
}

// ---------------------------------------------------------------------------
// saveAuthState produces valid JSON
// ---------------------------------------------------------------------------

func TestSaveAuthState_WritesValidJSON(t *testing.T) {
	setupAuthTestDir(t)

	state := &AuthState{
		Token:       "check-json",
		ExpiresAt:   time.Now().Add(10 * time.Minute),
		TenantID:    "t",
		UserUPN:     "u",
		IsConnected: true,
	}
	if err := saveAuthState(state); err != nil {
		t.Fatalf("saveAuthState failed: %v", err)
	}

	path := filepath.Join(authDirOverride, "token.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read token file: %v", err)
	}

	var parsed map[string]json.RawMessage
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Errorf("saved file is not valid JSON: %v", err)
	}
}

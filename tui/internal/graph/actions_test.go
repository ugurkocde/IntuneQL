package graph

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSyncDevice_PostMethodAndURL(t *testing.T) {
	var gotMethod, gotPath, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	old := GraphBetaBase
	GraphBetaBase = srv.URL
	defer func() { GraphBetaBase = old }()

	err := SyncDevice("test-token-123", "device-abc")
	if err != nil {
		t.Fatalf("SyncDevice() error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/deviceManagement/managedDevices/device-abc/syncDevice" {
		t.Errorf("path = %q, want /deviceManagement/managedDevices/device-abc/syncDevice", gotPath)
	}
	if gotAuth != "Bearer test-token-123" {
		t.Errorf("auth = %q, want %q", gotAuth, "Bearer test-token-123")
	}
}

func TestRebootDevice_PostMethodAndURL(t *testing.T) {
	var gotMethod, gotPath, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	old := GraphBetaBase
	GraphBetaBase = srv.URL
	defer func() { GraphBetaBase = old }()

	err := RebootDevice("my-token", "dev-xyz")
	if err != nil {
		t.Fatalf("RebootDevice() error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/deviceManagement/managedDevices/dev-xyz/rebootNow" {
		t.Errorf("path = %q, want /deviceManagement/managedDevices/dev-xyz/rebootNow", gotPath)
	}
	if gotAuth != "Bearer my-token" {
		t.Errorf("auth = %q, want %q", gotAuth, "Bearer my-token")
	}
}

func TestRetireDevice_PostMethodAndURL(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	old := GraphBetaBase
	GraphBetaBase = srv.URL
	defer func() { GraphBetaBase = old }()

	err := RetireDevice("token", "dev-123")
	if err != nil {
		t.Fatalf("RetireDevice() error: %v", err)
	}

	if gotPath != "/deviceManagement/managedDevices/dev-123/retire" {
		t.Errorf("path = %q, want /deviceManagement/managedDevices/dev-123/retire", gotPath)
	}
}

func TestWipeDevice_PostBodyContainsExpectedFields(t *testing.T) {
	var gotPath string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	old := GraphBetaBase
	GraphBetaBase = srv.URL
	defer func() { GraphBetaBase = old }()

	err := WipeDevice("token", "dev-456")
	if err != nil {
		t.Fatalf("WipeDevice() error: %v", err)
	}

	if gotPath != "/deviceManagement/managedDevices/dev-456/wipe" {
		t.Errorf("path = %q, want /deviceManagement/managedDevices/dev-456/wipe", gotPath)
	}

	var body map[string]interface{}
	if err := json.Unmarshal(gotBody, &body); err != nil {
		t.Fatalf("cannot parse wipe body: %v", err)
	}

	if body["keepEnrollmentData"] != false {
		t.Errorf("keepEnrollmentData = %v, want false", body["keepEnrollmentData"])
	}
	if body["keepUserData"] != false {
		t.Errorf("keepUserData = %v, want false", body["keepUserData"])
	}
}

func TestPostAction_ContentTypeHeader(t *testing.T) {
	var gotContentType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	old := GraphBetaBase
	GraphBetaBase = srv.URL
	defer func() { GraphBetaBase = old }()

	err := SyncDevice("token", "device")
	if err != nil {
		t.Fatalf("SyncDevice() error: %v", err)
	}

	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q, want %q", gotContentType, "application/json")
	}
}

func TestPostAction_Error400(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":{"code":"BadRequest","message":"invalid device ID"}}`))
	}))
	defer srv.Close()

	old := GraphBetaBase
	GraphBetaBase = srv.URL
	defer func() { GraphBetaBase = old }()

	err := SyncDevice("token", "bad-device")
	if err == nil {
		t.Fatal("expected error for 400 response")
	}
	if !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %q, should contain status code 400", err.Error())
	}
	if !strings.Contains(err.Error(), "BadRequest") {
		t.Errorf("error = %q, should contain error body", err.Error())
	}
}

func TestPostAction_Error500(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":{"code":"InternalServerError","message":"something broke"}}`))
	}))
	defer srv.Close()

	old := GraphBetaBase
	GraphBetaBase = srv.URL
	defer func() { GraphBetaBase = old }()

	err := RebootDevice("token", "device")
	if err == nil {
		t.Fatal("expected error for 500 response")
	}
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %q, should contain status code 500", err.Error())
	}
}

func TestPostAction_Error403(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":{"code":"Forbidden","message":"insufficient permissions"}}`))
	}))
	defer srv.Close()

	old := GraphBetaBase
	GraphBetaBase = srv.URL
	defer func() { GraphBetaBase = old }()

	err := WipeDevice("token", "device")
	if err == nil {
		t.Fatal("expected error for 403 response")
	}
	if !strings.Contains(err.Error(), "403") {
		t.Errorf("error = %q, should contain status code 403", err.Error())
	}
}

func TestPostAction_SuccessRange(t *testing.T) {
	// Test 200, 202, 204 all succeed
	for _, code := range []int{200, 202, 204} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(code)
			}))
			defer srv.Close()

			old := GraphBetaBase
			GraphBetaBase = srv.URL
			defer func() { GraphBetaBase = old }()

			err := SyncDevice("token", "device")
			if err != nil {
				t.Errorf("SyncDevice() with %d response should succeed, got: %v", code, err)
			}
		})
	}
}

func TestSyncDevice_NilBody(t *testing.T) {
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	old := GraphBetaBase
	GraphBetaBase = srv.URL
	defer func() { GraphBetaBase = old }()

	err := SyncDevice("token", "device")
	if err != nil {
		t.Fatalf("SyncDevice() error: %v", err)
	}

	if len(gotBody) != 0 {
		t.Errorf("SyncDevice body should be empty, got %q", string(gotBody))
	}
}

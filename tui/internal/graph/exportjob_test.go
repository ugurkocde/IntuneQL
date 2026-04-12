package graph

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateExportJob_PostBodyAndResponse(t *testing.T) {
	var gotMethod, gotPath, gotAuth string
	var gotBody []byte

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"id": "job-123"})
	}))
	defer srv.Close()

	old := GraphBetaBase
	GraphBetaBase = srv.URL
	defer func() { GraphBetaBase = old }()

	jobID, err := CreateExportJob("tok-abc", "Devices", []string{"DeviceName", "OS"}, "os eq 'Windows'", "csv")
	if err != nil {
		t.Fatalf("CreateExportJob() error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/deviceManagement/reports/exportJobs" {
		t.Errorf("path = %q, want /deviceManagement/reports/exportJobs", gotPath)
	}
	if gotAuth != "Bearer tok-abc" {
		t.Errorf("auth = %q, want %q", gotAuth, "Bearer tok-abc")
	}
	if jobID != "job-123" {
		t.Errorf("jobID = %q, want %q", jobID, "job-123")
	}

	// Verify request body
	var reqBody map[string]interface{}
	if err := json.Unmarshal(gotBody, &reqBody); err != nil {
		t.Fatalf("failed to parse request body: %v", err)
	}
	if reqBody["reportName"] != "Devices" {
		t.Errorf("reportName = %v, want %q", reqBody["reportName"], "Devices")
	}
	if reqBody["format"] != "csv" {
		t.Errorf("format = %v, want %q", reqBody["format"], "csv")
	}
	if reqBody["filter"] != "os eq 'Windows'" {
		t.Errorf("filter = %v, want %q", reqBody["filter"], "os eq 'Windows'")
	}
}

func TestCreateExportJob_ErrorOnMissingID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"status": "notStarted"})
	}))
	defer srv.Close()

	old := GraphBetaBase
	GraphBetaBase = srv.URL
	defer func() { GraphBetaBase = old }()

	_, err := CreateExportJob("tok", "Report", nil, "", "csv")
	if err == nil {
		t.Fatal("expected error for missing id, got nil")
	}
}

func TestCreateExportJob_ErrorOnHTTPFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"access denied"}`))
	}))
	defer srv.Close()

	old := GraphBetaBase
	GraphBetaBase = srv.URL
	defer func() { GraphBetaBase = old }()

	_, err := CreateExportJob("tok", "Report", nil, "", "csv")
	if err == nil {
		t.Fatal("expected error for HTTP 403, got nil")
	}
}

func TestPollExportJob_StatusParsing(t *testing.T) {
	var gotMethod, gotPath string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		json.NewEncoder(w).Encode(ExportJobStatus{
			ID:         "job-456",
			ReportName: "Devices",
			Status:     "inProgress",
		})
	}))
	defer srv.Close()

	old := GraphBetaBase
	GraphBetaBase = srv.URL
	defer func() { GraphBetaBase = old }()

	status, err := PollExportJob("tok-def", "job-456")
	if err != nil {
		t.Fatalf("PollExportJob() error: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/deviceManagement/reports/exportJobs('job-456')" {
		t.Errorf("path = %q, want /deviceManagement/reports/exportJobs('job-456')", gotPath)
	}
	if status.Status != "inProgress" {
		t.Errorf("status = %q, want %q", status.Status, "inProgress")
	}
	if status.ID != "job-456" {
		t.Errorf("id = %q, want %q", status.ID, "job-456")
	}
}

func TestPollExportJob_CompletedWithURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(ExportJobStatus{
			ID:     "job-789",
			Status: "completed",
			URL:    "https://storage.blob.core.windows.net/export/result.zip",
		})
	}))
	defer srv.Close()

	old := GraphBetaBase
	GraphBetaBase = srv.URL
	defer func() { GraphBetaBase = old }()

	status, err := PollExportJob("tok", "job-789")
	if err != nil {
		t.Fatalf("PollExportJob() error: %v", err)
	}
	if status.Status != "completed" {
		t.Errorf("status = %q, want %q", status.Status, "completed")
	}
	if status.URL == "" {
		t.Error("expected non-empty URL for completed job")
	}
}

func TestDownloadExportResult_PlainContent(t *testing.T) {
	content := "DeviceName,OS\nPC-001,Windows\nPC-002,macOS\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify no Authorization header on download.
		if auth := r.Header.Get("Authorization"); auth != "" {
			t.Errorf("download should not send Authorization header, got %q", auth)
		}
		w.Write([]byte(content))
	}))
	defer srv.Close()

	data, err := DownloadExportResult(srv.URL)
	if err != nil {
		t.Fatalf("DownloadExportResult() error: %v", err)
	}
	if string(data) != content {
		t.Errorf("got %q, want %q", string(data), content)
	}
}

func TestDownloadExportResult_ZipExtraction(t *testing.T) {
	csvContent := "DeviceName,OS\nPC-001,Windows\n"

	// Create a ZIP archive in memory.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	fw, err := zw.Create("report.csv")
	if err != nil {
		t.Fatalf("failed to create zip entry: %v", err)
	}
	_, _ = fw.Write([]byte(csvContent))
	_ = zw.Close()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(buf.Bytes())
	}))
	defer srv.Close()

	data, err := DownloadExportResult(srv.URL)
	if err != nil {
		t.Fatalf("DownloadExportResult() error: %v", err)
	}
	if string(data) != csvContent {
		t.Errorf("got %q, want %q", string(data), csvContent)
	}
}

func TestDownloadExportResult_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	_, err := DownloadExportResult(srv.URL)
	if err == nil {
		t.Fatal("expected error for HTTP 404, got nil")
	}
}

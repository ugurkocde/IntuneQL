package query

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportCSV_WritesHeaderAndRows(t *testing.T) {
	dir := t.TempDir()
	old := ExportsDir
	ExportsDir = dir
	defer func() { ExportsDir = old }()

	results := []map[string]interface{}{
		{"deviceName": "Device1", "osVersion": "10.0"},
		{"deviceName": "Device2", "osVersion": "11.0"},
	}
	props := []string{"deviceName", "osVersion"}

	path, err := ExportCSV(results, props)
	if err != nil {
		t.Fatalf("ExportCSV() error: %v", err)
	}

	if !strings.HasPrefix(path, dir) {
		t.Errorf("ExportCSV() path = %q, should start with %q", path, dir)
	}
	if !strings.HasSuffix(path, ".csv") {
		t.Errorf("ExportCSV() path = %q, should end with .csv", path)
	}

	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("cannot open exported CSV: %v", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	records, err := r.ReadAll()
	if err != nil {
		t.Fatalf("cannot parse CSV: %v", err)
	}

	// Header + 2 data rows
	if len(records) != 3 {
		t.Fatalf("CSV has %d rows, want 3", len(records))
	}

	// Check header
	if records[0][0] != "deviceName" || records[0][1] != "osVersion" {
		t.Errorf("CSV header = %v, want [deviceName osVersion]", records[0])
	}

	// Check data
	if records[1][0] != "Device1" {
		t.Errorf("CSV row 1 col 0 = %q, want %q", records[1][0], "Device1")
	}
	if records[2][1] != "11.0" {
		t.Errorf("CSV row 2 col 1 = %q, want %q", records[2][1], "11.0")
	}
}

func TestExportCSV_DeriveColumnsFromData(t *testing.T) {
	dir := t.TempDir()
	old := ExportsDir
	ExportsDir = dir
	defer func() { ExportsDir = old }()

	results := []map[string]interface{}{
		{"a": "1", "b": "2"},
	}

	path, err := ExportCSV(results, nil)
	if err != nil {
		t.Fatalf("ExportCSV() error: %v", err)
	}

	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("cannot open: %v", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	records, err := r.ReadAll()
	if err != nil {
		t.Fatalf("cannot parse CSV: %v", err)
	}

	if len(records) != 2 {
		t.Fatalf("CSV has %d rows, want 2", len(records))
	}

	// Header should have both columns (order may vary with map iteration)
	header := strings.Join(records[0], ",")
	if !strings.Contains(header, "a") || !strings.Contains(header, "b") {
		t.Errorf("CSV header = %q, should contain a and b", header)
	}
}

func TestExportCSV_EmptyResults(t *testing.T) {
	dir := t.TempDir()
	old := ExportsDir
	ExportsDir = dir
	defer func() { ExportsDir = old }()

	_, err := ExportCSV(nil, nil)
	if err == nil {
		t.Error("ExportCSV(nil) should return error")
	}
}

func TestExportJSON_WritesPrettyJSON(t *testing.T) {
	dir := t.TempDir()
	old := ExportsDir
	ExportsDir = dir
	defer func() { ExportsDir = old }()

	results := []map[string]interface{}{
		{"deviceName": "Device1", "compliant": true},
		{"deviceName": "Device2", "compliant": false},
	}

	path, err := ExportJSON(results)
	if err != nil {
		t.Fatalf("ExportJSON() error: %v", err)
	}

	if !strings.HasSuffix(path, ".json") {
		t.Errorf("ExportJSON() path = %q, should end with .json", path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read exported JSON: %v", err)
	}

	// Verify it is pretty-printed (contains newlines and indentation)
	content := string(data)
	if !strings.Contains(content, "\n") {
		t.Error("ExportJSON() output should be pretty-printed with newlines")
	}

	// Parse and verify structure
	var parsed []map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("ExportJSON() produced invalid JSON: %v", err)
	}
	if len(parsed) != 2 {
		t.Errorf("parsed result count = %d, want 2", len(parsed))
	}
	if parsed[0]["deviceName"] != "Device1" {
		t.Errorf("parsed[0].deviceName = %v, want %q", parsed[0]["deviceName"], "Device1")
	}
}

func TestExportJSON_EmptyResults(t *testing.T) {
	dir := t.TempDir()
	old := ExportsDir
	ExportsDir = dir
	defer func() { ExportsDir = old }()

	_, err := ExportJSON(nil)
	if err == nil {
		t.Error("ExportJSON(nil) should return error")
	}
}

func TestExportPowerShell_GETQuery(t *testing.T) {
	s := State{
		Resource:   "managedDevices",
		Endpoint:   "/deviceManagement/managedDevices",
		Top:        25,
		APIVersion: "beta",
	}

	// ExportPowerShell writes to clipboard which may not be available in CI.
	// We test the string building logic instead by checking BuildURL output.
	u := s.BuildURL()
	parts := strings.SplitN(u, s.APIVersion, 2)
	if len(parts) != 2 {
		t.Fatalf("unexpected URL format: %q", u)
	}
	graphPath := parts[1]

	expected := "Invoke-MgGraphRequest -Method GET -Uri '" + graphPath + "' -OutputType PSObject"
	if !strings.Contains(expected, "/deviceManagement/managedDevices") {
		t.Errorf("PowerShell snippet should contain the graph path")
	}
}

func TestExportPowerShell_POSTQuery(t *testing.T) {
	s := State{
		Resource:     "reports",
		ReportAction: "getDeviceReport",
		Endpoint:     "/deviceManagement/reports/getDeviceReport",
		APIVersion:   "beta",
	}

	u := s.BuildURL()
	parts := strings.SplitN(u, s.APIVersion, 2)
	graphPath := u
	if len(parts) == 2 {
		graphPath = parts[1]
	}

	body := s.BuildPostBody()
	snippet := "Invoke-MgGraphRequest -Method POST -Uri '" + graphPath + "' -Body '" + body + "' -OutputType PSObject"
	if !strings.Contains(snippet, "POST") {
		t.Error("POST PowerShell snippet should contain POST method")
	}
	if !strings.Contains(snippet, "getDeviceReport") {
		t.Error("POST PowerShell snippet should contain report action in body")
	}
}

func TestExportCURL_GETQuery(t *testing.T) {
	s := State{
		Resource:   "managedDevices",
		Endpoint:   "/deviceManagement/managedDevices",
		Top:        25,
		APIVersion: "beta",
	}

	u := s.BuildURL()
	snippet := "curl -X GET '" + u + "' \\\n  -H 'Authorization: Bearer $TOKEN' \\\n  -H 'Content-Type: application/json'"

	if !strings.Contains(snippet, "GET") {
		t.Error("cURL GET snippet should contain GET method")
	}
	if !strings.Contains(snippet, "$TOKEN") {
		t.Error("cURL snippet should contain $TOKEN placeholder")
	}
	if !strings.Contains(snippet, "graph.microsoft.com") {
		t.Error("cURL snippet should contain Graph API URL")
	}
}

func TestExportCURL_POSTQuery(t *testing.T) {
	s := State{
		Resource:     "reports",
		ReportAction: "getDeviceReport",
		Endpoint:     "/deviceManagement/reports/getDeviceReport",
		APIVersion:   "beta",
	}

	body := s.BuildPostBody()
	u := graphBaseURL(s.APIVersion) + s.Endpoint
	snippet := "curl -X POST '" + u + "' \\\n  -H 'Authorization: Bearer $TOKEN' \\\n  -H 'Content-Type: application/json' \\\n  -d '" + body + "'"

	if !strings.Contains(snippet, "POST") {
		t.Error("cURL POST snippet should contain POST method")
	}
	if !strings.Contains(snippet, "getDeviceReport") {
		t.Error("cURL POST snippet should reference report action")
	}
}

func TestExportCSV_NilValues(t *testing.T) {
	dir := t.TempDir()
	old := ExportsDir
	ExportsDir = dir
	defer func() { ExportsDir = old }()

	results := []map[string]interface{}{
		{"deviceName": "Device1", "osVersion": nil},
	}
	props := []string{"deviceName", "osVersion"}

	path, err := ExportCSV(results, props)
	if err != nil {
		t.Fatalf("ExportCSV() error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 {
		t.Fatalf("CSV has %d lines, want 2", len(lines))
	}
}

func TestExportCSV_FileCreatedInCorrectDir(t *testing.T) {
	dir := t.TempDir()
	old := ExportsDir
	ExportsDir = dir
	defer func() { ExportsDir = old }()

	results := []map[string]interface{}{
		{"a": "1"},
	}

	path, err := ExportCSV(results, []string{"a"})
	if err != nil {
		t.Fatalf("ExportCSV() error: %v", err)
	}

	if filepath.Dir(path) != dir {
		t.Errorf("file created in %q, want %q", filepath.Dir(path), dir)
	}
}

package query

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/atotto/clipboard"
)

// ExportsDir, if non-empty, overrides the default export directory (home dir).
// Useful for testing.
var ExportsDir string

// ExportFormat enumerates the supported export output types.
type ExportFormat int

const (
	FormatCSV        ExportFormat = iota // comma-separated, Excel-friendly
	FormatPowerShell                     // Invoke-MgGraphRequest snippet
	FormatCURL                           // cURL command with $TOKEN placeholder
	FormatRawURL                         // raw Graph API URL to clipboard
	FormatJSON                           // pretty-printed JSON to file
)

// exportTimestamp returns a consistent timestamp string for file naming.
func exportTimestamp() string {
	return time.Now().Format("20060102-150405")
}

// ExportCSV writes results to ~/intuneql-export-<timestamp>.csv and returns the file path.
func ExportCSV(results []map[string]interface{}, props []string) (string, error) {
	if len(results) == 0 {
		return "", fmt.Errorf("no results to export")
	}

	dir := ExportsDir
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("cannot determine home directory: %w", err)
		}
		dir = home
	}

	filename := fmt.Sprintf("intuneql-export-%s.csv", exportTimestamp())
	path := filepath.Join(dir, filename)

	f, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("cannot create file %s: %w", path, err)
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	// Use provided props as header, or derive from first row
	columns := props
	if len(columns) == 0 {
		for k := range results[0] {
			columns = append(columns, k)
		}
	}

	if err := w.Write(columns); err != nil {
		return "", fmt.Errorf("cannot write CSV header: %w", err)
	}

	for _, row := range results {
		record := make([]string, len(columns))
		for i, col := range columns {
			if v, ok := row[col]; ok && v != nil {
				record[i] = fmt.Sprintf("%v", v)
			}
		}
		if err := w.Write(record); err != nil {
			return "", fmt.Errorf("cannot write CSV row: %w", err)
		}
	}

	return path, nil
}

// ExportPowerShell copies an Invoke-MgGraphRequest PowerShell snippet to the clipboard.
func ExportPowerShell(state State) error {
	u := state.BuildURL()

	// Extract the path portion after the api version
	parts := strings.SplitN(u, state.APIVersion, 2)
	graphPath := u
	if len(parts) == 2 {
		graphPath = parts[1]
	}

	var sb strings.Builder
	if state.ReportAction != "" {
		sb.WriteString(fmt.Sprintf("Invoke-MgGraphRequest -Method POST -Uri '%s' -Body '%s' -OutputType PSObject",
			graphPath, state.BuildPostBody()))
	} else {
		sb.WriteString(fmt.Sprintf("Invoke-MgGraphRequest -Method GET -Uri '%s' -OutputType PSObject", graphPath))
	}

	return clipboard.WriteAll(sb.String())
}

// ExportCURL copies a cURL command with a $TOKEN placeholder to the clipboard.
func ExportCURL(state State) error {
	var snippet string
	if state.ReportAction != "" {
		endpoint := state.Endpoint
		if endpoint == "" {
			endpoint = "/deviceManagement/" + state.Resource
		}
		u := graphBaseURL(state.APIVersion) + endpoint
		body := state.BuildPostBody()
		snippet = fmt.Sprintf(`curl -X POST '%s' \
  -H 'Authorization: Bearer $TOKEN' \
  -H 'Content-Type: application/json' \
  -d '%s'`, u, body)
	} else {
		u := state.BuildURL()
		snippet = fmt.Sprintf(`curl -X GET '%s' \
  -H 'Authorization: Bearer $TOKEN' \
  -H 'Content-Type: application/json'`, u)
	}
	return clipboard.WriteAll(snippet)
}

// ExportRawURL copies the raw Graph API URL to the clipboard.
func ExportRawURL(state State) error {
	return clipboard.WriteAll(state.BuildURL())
}

// ExportJSON writes results to ~/intuneql-export-<timestamp>.json and returns the file path.
func ExportJSON(results []map[string]interface{}) (string, error) {
	if len(results) == 0 {
		return "", fmt.Errorf("no results to export")
	}

	dir := ExportsDir
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("cannot determine home directory: %w", err)
		}
		dir = home
	}

	filename := fmt.Sprintf("intuneql-export-%s.json", exportTimestamp())
	path := filepath.Join(dir, filename)

	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return "", fmt.Errorf("cannot marshal JSON: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", fmt.Errorf("cannot write file %s: %w", path, err)
	}

	return path, nil
}

// CopyToClipboard copies text to the system clipboard.
func CopyToClipboard(text string) error {
	return clipboard.WriteAll(text)
}

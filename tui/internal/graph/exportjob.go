package graph

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ExportJobStatus represents the status of a Graph API export job.
type ExportJobStatus struct {
	ID           string `json:"id"`
	ReportName   string `json:"reportName"`
	Status       string `json:"status"` // notStarted, inProgress, completed, failed
	URL          string `json:"url"`    // download URL when completed
	ExpirationAt string `json:"expirationDateTime"`
	RequestedAt  string `json:"requestDateTime"`
}

// exportJobRequest is the POST body for creating an export job.
type exportJobRequest struct {
	ReportName string   `json:"reportName"`
	Select     []string `json:"select,omitempty"`
	Filter     string   `json:"filter,omitempty"`
	Format     string   `json:"format,omitempty"`
}

// CreateExportJob creates a new export job and returns the job ID.
// It POSTs to /deviceManagement/reports/exportJobs with the given parameters.
func CreateExportJob(token, reportName string, selectProps []string, filter string, format string) (string, error) {
	url := fmt.Sprintf("%s/deviceManagement/reports/exportJobs", GraphBetaBase)

	reqBody := exportJobRequest{
		ReportName: reportName,
		Select:     selectProps,
		Filter:     filter,
		Format:     format,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal export job request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create export job request: %w", err)
	}
	req.ContentLength = int64(len(bodyBytes))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("export job creation request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read export job response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("export job creation failed with status %d: %s", resp.StatusCode, truncateError(respBody))
	}

	var result struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("failed to parse export job response: %w", err)
	}

	if result.ID == "" {
		return "", fmt.Errorf("export job response missing id field")
	}

	return result.ID, nil
}

// PollExportJob checks the status of an export job.
func PollExportJob(token, jobID string) (*ExportJobStatus, error) {
	url := fmt.Sprintf("%s/deviceManagement/reports/exportJobs('%s')", GraphBetaBase, jobID)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create poll request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("poll request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read poll response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("poll request failed with status %d: %s", resp.StatusCode, truncateError(body))
	}

	var status ExportJobStatus
	if err := json.Unmarshal(body, &status); err != nil {
		return nil, fmt.Errorf("failed to parse poll response: %w", err)
	}

	return &status, nil
}

// DownloadExportResult downloads the export result from the given URL.
// The URL is a pre-authenticated link to a ZIP file. This function downloads
// and extracts the first file from the ZIP archive.
func DownloadExportResult(url string) ([]byte, error) {
	// No Authorization header needed -- the URL is pre-signed.
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("download request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("download failed with status %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read download response: %w", err)
	}

	// Try to extract from ZIP. If it fails, return the raw data
	// (some endpoints may return uncompressed data).
	extracted, err := extractFirstFileFromZip(data)
	if err != nil {
		// Not a valid ZIP -- return raw content.
		return data, nil
	}

	return extracted, nil
}

// extractFirstFileFromZip extracts the contents of the first file in a ZIP archive.
func extractFirstFileFromZip(data []byte) ([]byte, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("failed to open zip: %w", err)
	}

	if len(reader.File) == 0 {
		return nil, fmt.Errorf("zip archive is empty")
	}

	f, err := reader.File[0].Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file in zip: %w", err)
	}
	defer f.Close()

	content, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("failed to read file from zip: %w", err)
	}

	return content, nil
}

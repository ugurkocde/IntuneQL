package graph

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// tokenExpiry parses the exp claim from a JWT access token.
// Falls back to now+50min if parsing fails.
func tokenExpiry(rawToken string) time.Time {
	fallback := time.Now().Add(50 * time.Minute)
	parts := strings.Split(rawToken, ".")
	if len(parts) != 3 {
		return fallback
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return fallback
	}
	var claims struct {
		Exp int64 `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil || claims.Exp == 0 {
		return fallback
	}
	return time.Unix(claims.Exp, 0)
}

// AuthState holds the current authentication state.
type AuthState struct {
	Token       string    `json:"token"`
	ExpiresAt   time.Time `json:"expiresAt"`
	Scopes      []string  `json:"scopes"`
	TenantID    string    `json:"tenantId"`
	UserUPN     string    `json:"userUpn"`
	IsConnected bool      `json:"isConnected"`
	AuthMethod  string    `json:"authMethod"`
}

// authDirOverride, if non-empty, overrides ~/.intuneql for auth state
// persistence. Used for testing.
var authDirOverride string

// tokenCachePath returns the path to ~/.intuneql/token.json.
func tokenCachePath() (string, error) {
	if authDirOverride != "" {
		if err := os.MkdirAll(authDirOverride, 0o700); err != nil {
			return "", fmt.Errorf("cannot create config directory: %w", err)
		}
		return filepath.Join(authDirOverride, "token.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}
	dir := filepath.Join(home, ".intuneql")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("cannot create config directory: %w", err)
	}
	return filepath.Join(dir, "token.json"), nil
}

// saveAuthState persists the auth state to disk.
func saveAuthState(state *AuthState) error {
	path, err := tokenCachePath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// LoadAuthState loads persisted auth state from disk and validates it.
// Returns nil if no state exists or the token has expired.
func LoadAuthState() *AuthState {
	path, err := tokenCachePath()
	if err != nil {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var state AuthState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil
	}
	// Reject expired tokens
	if time.Now().After(state.ExpiresAt) {
		state.IsConnected = false
		state.Token = ""
		return &state
	}
	return &state
}

// SignOut clears the cached token file, disconnects the MgGraph session,
// and removes the MSAL persistent token cache so the next sign-in forces
// an interactive browser prompt.
func SignOut() {
	// Remove the cached token.
	if path, err := tokenCachePath(); err == nil {
		os.Remove(path)
	}
	// Disconnect MgGraph session (best-effort, ignore errors).
	_, _ = runPowerShell("Import-Module Microsoft.Graph.Authentication -ErrorAction SilentlyContinue; Disconnect-MgGraph -ErrorAction SilentlyContinue")
	// Clear the MSAL persistent token cache. Without this, Connect-MgGraph
	// silently reuses cached refresh tokens and skips the browser prompt.
	clearMSALCache()
}

// clearMSALCache removes the Microsoft.Graph MSAL token cache files.
// The cache location varies by platform.
func clearMSALCache() {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	var cacheDirs []string
	switch runtime.GOOS {
	case "darwin":
		cacheDirs = []string{
			filepath.Join(home, "Library", "Application Support", ".IdentityService"),
		}
	case "linux":
		cacheDirs = []string{
			filepath.Join(home, ".local", "share", ".IdentityService"),
		}
	case "windows":
		if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
			cacheDirs = []string{
				filepath.Join(localAppData, ".IdentityService"),
			}
		}
	}
	for _, dir := range cacheDirs {
		// Only remove the mg.msal.cache.* files, not the entire directory
		// in case other apps share it.
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), "mg.msal.cache") {
				os.Remove(filepath.Join(dir, e.Name()))
			}
		}
	}
}

// ClearCache removes the entire ~/.intuneql directory (token, history,
// workspace, exports, personal queries). Config is preserved.
// Returns the path that was removed for display purposes.
func ClearCache() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".intuneql")

	// Preserve config.json by reading it first.
	configPath := filepath.Join(dir, "config.json")
	configData, configErr := os.ReadFile(configPath)

	// Disconnect MgGraph session before clearing.
	_, _ = runPowerShell("Import-Module Microsoft.Graph.Authentication -ErrorAction SilentlyContinue; Disconnect-MgGraph -ErrorAction SilentlyContinue")

	if err := os.RemoveAll(dir); err != nil {
		return dir, fmt.Errorf("failed to remove %s: %w", dir, err)
	}

	// Restore config.json if it existed.
	if configErr == nil && len(configData) > 0 {
		os.MkdirAll(dir, 0o700)
		os.WriteFile(configPath, configData, 0o600)
	}

	return dir, nil
}

// runPowerShell executes a PowerShell script, trying pwsh first and
// falling back to powershell on Windows.
func runPowerShell(script string) ([]byte, error) {
	cmd := exec.Command("pwsh", "-NoProfile", "-Command", script)
	out, err := cmd.Output()
	if err != nil {
		if runtime.GOOS == "windows" {
			cmd = exec.Command("powershell", "-NoProfile", "-Command", script)
			out, err = cmd.Output()
		}
		if err != nil {
			if isExecNotFound(err) {
				return nil, fmt.Errorf("PowerShell (pwsh) is required but not found. Install from https://aka.ms/powershell")
			}
			return nil, fmt.Errorf("PowerShell command failed: %w", err)
		}
	}
	return out, nil
}

// isExecNotFound checks if the error is due to the executable not being found.
func isExecNotFound(err error) bool {
	var execErr *exec.Error
	return errors.As(err, &execErr) && errors.Is(execErr.Err, exec.ErrNotFound)
}

// psGetToken is a PowerShell snippet that extracts an access token from
// the current Microsoft.Graph.Authentication session. It works with both
// v1.x (no Get-MgAccessToken) and v2.x+ of the module.
const psGetToken = `
if (Get-Command 'Get-MgAccessToken' -ErrorAction SilentlyContinue) {
    $tokenResponse = Get-MgAccessToken -ResourceUrl 'https://graph.microsoft.com'
    if ($tokenResponse -is [string]) { $tokenResponse } else { $tokenResponse.AccessToken }
} else {
    # Fallback for older Microsoft.Graph.Authentication (v1.x):
    # make a lightweight Graph call and extract the bearer token from the auth header.
    $resp = Invoke-MgGraphRequest -Uri 'https://graph.microsoft.com/v1.0/organization?$select=id' -Method GET -OutputType HttpResponseMessage
    $resp.RequestMessage.Headers.Authorization.Parameter
}
`

// AuthCommand returns an *exec.Cmd that performs interactive browser sign-in
// via Microsoft.Graph.Authentication and writes the token to ~/.intuneql/token.json.
// The command needs full terminal access (stdin/stdout/stderr) so the browser
// auth flow can work. Use with tea.ExecProcess to suspend the TUI during sign-in.
func AuthCommand(scopes []string) *exec.Cmd {
	quoted := make([]string, len(scopes))
	for i, s := range scopes {
		escaped := strings.ReplaceAll(s, "'", "''")
		quoted[i] = "'" + escaped + "'"
	}
	scopeList := strings.Join(quoted, ",")

	tokenPath, _ := tokenCachePath()
	escapedPath := strings.ReplaceAll(tokenPath, "'", "''")

	script := fmt.Sprintf(`
Import-Module Microsoft.Graph.Authentication -ErrorAction Stop
$scopes = @(%s)
Write-Host 'Signing in to Microsoft Graph...' -ForegroundColor Cyan
Write-Host 'A browser window will open for authentication.' -ForegroundColor Yellow
Write-Host ''
Connect-MgGraph -Scopes $scopes -NoWelcome -ErrorAction Stop
$ctx = Get-MgContext
if (-not $ctx) { throw 'Failed to establish Microsoft Graph context' }
$token = %s
if (-not $token) { throw 'Failed to obtain access token' }
$data = @{
    token       = $token
    expiresAt   = (Get-Date).AddMinutes(50).ToString('o')
    tenantId    = $ctx.TenantId
    userUpn     = $ctx.Account
    scopes      = @($ctx.Scopes)
    isConnected = $true
    authMethod  = 'msgraph'
} | ConvertTo-Json -Depth 3
$dir = Split-Path '%s'
if (-not (Test-Path $dir)) { New-Item -ItemType Directory -Path $dir -Force | Out-Null }
if (-not $IsWindows) { & chmod 700 $dir 2>$null }
$tokenPath = '%s'
Set-Content $tokenPath $data -Force
if (-not $IsWindows) { & chmod 600 $tokenPath 2>$null }
Write-Host ''
Write-Host ('Signed in as ' + $ctx.Account) -ForegroundColor Green
`, scopeList, psGetToken, escapedPath, escapedPath)

	shell := "pwsh"
	if runtime.GOOS == "windows" {
		if _, err := exec.LookPath("pwsh"); err != nil {
			shell = "powershell"
		}
	}
	return exec.Command(shell, "-NoProfile", "-Command", script)
}

// Authenticate shells out to PowerShell to sign in via
// Microsoft.Graph.Authentication and returns the auth state.
// This captures stdout and is intended for non-interactive (silent) refresh.
// For interactive sign-in from within the TUI, use AuthCommand with tea.ExecProcess.
func Authenticate(scopes []string) (*AuthState, error) {
	quoted := make([]string, len(scopes))
	for i, s := range scopes {
		escaped := strings.ReplaceAll(s, "'", "''")
		quoted[i] = "'" + escaped + "'"
	}
	scopeList := strings.Join(quoted, ",")

	script := fmt.Sprintf(`
Import-Module Microsoft.Graph.Authentication -ErrorAction Stop
$scopes = @(%s)
Connect-MgGraph -Scopes $scopes -NoWelcome -ErrorAction Stop
$ctx = Get-MgContext
if (-not $ctx) { throw 'Failed to establish Microsoft Graph context' }
$token = %s
if (-not $token) { throw 'Failed to obtain access token' }
@{
    token    = $token
    tenantId = $ctx.TenantId
    userUpn  = $ctx.Account
    scopes   = @($ctx.Scopes)
} | ConvertTo-Json -Depth 3
`, scopeList, psGetToken)

	out, err := runPowerShell(script)
	if err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	var result struct {
		Token    string   `json:"token"`
		TenantID string   `json:"tenantId"`
		UserUPN  string   `json:"userUpn"`
		Scopes   []string `json:"scopes"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		return nil, fmt.Errorf("failed to parse auth response: %w", err)
	}

	if result.Token == "" {
		return nil, fmt.Errorf("received empty token from Microsoft Graph")
	}

	state := &AuthState{
		Token:       result.Token,
		ExpiresAt:   tokenExpiry(result.Token),
		Scopes:      result.Scopes,
		TenantID:    result.TenantID,
		UserUPN:     result.UserUPN,
		IsConnected: true,
		AuthMethod:  "msgraph",
	}

	_ = saveAuthState(state) // non-fatal if it fails
	return state, nil
}

// RefreshIfNeeded checks if the token is expired or about to expire
// and attempts a refresh via PowerShell. If refresh fails, attempts
// a full re-authentication.
func RefreshIfNeeded(state *AuthState) error {
	if state == nil {
		return fmt.Errorf("no auth state")
	}

	// Refresh if token expires within 5 minutes
	if time.Until(state.ExpiresAt) > 5*time.Minute {
		return nil
	}

	// Try silent token refresh via PowerShell.
	// If it fails, return error so the caller can trigger interactive re-auth.
	if err := refreshViaMgGraph(state); err != nil {
		state.IsConnected = false
		return fmt.Errorf("token refresh failed: %w", err)
	}

	return nil
}

// refreshViaMgGraph shells out to PowerShell to get a fresh token
// from the Microsoft.Graph.Authentication module.
func refreshViaMgGraph(state *AuthState) error {
	script := fmt.Sprintf("Import-Module Microsoft.Graph.Authentication -ErrorAction Stop; %s", psGetToken)

	out, err := runPowerShell(script)
	if err != nil {
		state.IsConnected = false
		return fmt.Errorf("token refresh failed: %w", err)
	}

	token := strings.TrimSpace(string(out))
	if token == "" {
		state.IsConnected = false
		return fmt.Errorf("empty token from MgGraph refresh")
	}

	state.Token = token
	state.ExpiresAt = tokenExpiry(token)
	state.IsConnected = true

	if saveErr := saveAuthState(state); saveErr != nil {
		// Non-fatal
	}

	return nil
}

// CheckForUpdate queries the PowerShell Gallery for the latest IntuneQL
// module version. Returns the latest version string, or empty if the check
// fails or the current version is up to date.
func CheckForUpdate(currentVersion string) string {
	script := `(Find-Module IntuneQL -Repository PSGallery -ErrorAction Stop).Version.ToString()`
	out, err := runPowerShell(script)
	if err != nil {
		return ""
	}
	latest := strings.TrimSpace(string(out))
	if latest == "" {
		return ""
	}
	// Strip leading "v" for comparison.
	current := strings.TrimPrefix(strings.TrimPrefix(currentVersion, "v"), "V")
	if current == "" || current == latest {
		return ""
	}
	// Simple string comparison works for semver when format is consistent.
	if latest > current {
		return latest
	}
	return ""
}

// RunUpdate shells out to PowerShell to update the IntuneQL module.
func RunUpdate() *exec.Cmd {
	script := `
Write-Host 'Updating IntuneQL...' -ForegroundColor Cyan
Update-Module IntuneQL -Scope CurrentUser -Force -ErrorAction Stop
$v = (Get-Module IntuneQL -ListAvailable | Sort-Object Version -Descending | Select-Object -First 1).Version.ToString()
Write-Host "Updated to v$v" -ForegroundColor Green
Write-Host 'Restart IntuneQL to use the new version.' -ForegroundColor Yellow
`
	shell := "pwsh"
	if runtime.GOOS == "windows" {
		if _, err := exec.LookPath("pwsh"); err != nil {
			shell = "powershell"
		}
	}
	return exec.Command(shell, "-NoProfile", "-Command", script)
}

// ExecuteQuery performs an HTTP GET request against the Graph API.
func ExecuteQuery(token, url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("ConsistencyLevel", "eventual")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Graph API returned %d: %s", resp.StatusCode, truncateError(body))
	}

	return body, nil
}

// ExecutePostQuery performs an HTTP POST request against the Graph API.
// Used for report-type queries that require a POST body.
func ExecutePostQuery(token, url string, body []byte) ([]byte, error) {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.ContentLength = int64(len(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Graph API returned %d: %s", resp.StatusCode, truncateError(respBody))
	}

	return respBody, nil
}

// truncateError shortens an error response body for display.
func truncateError(body []byte) string {
	s := string(body)
	if len(s) > 500 {
		return s[:500] + "..."
	}
	return s
}

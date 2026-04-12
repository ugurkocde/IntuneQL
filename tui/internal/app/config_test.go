package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func setupTestDir(t *testing.T) {
	t.Helper()
	old := configDirOverride
	configDirOverride = t.TempDir()
	t.Cleanup(func() { configDirOverride = old })
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if !cfg.AI.Enabled {
		t.Errorf("AI.Enabled: got false, want true")
	}
	if cfg.AI.Endpoint != "http://localhost:11434" {
		t.Errorf("AI.Endpoint: got %q, want %q", cfg.AI.Endpoint, "http://localhost:11434")
	}
	if cfg.AI.Model != "llama3.2" {
		t.Errorf("AI.Model: got %q, want %q", cfg.AI.Model, "llama3.2")
	}
	if cfg.AI.Timeout != 60 {
		t.Errorf("AI.Timeout: got %d, want 60", cfg.AI.Timeout)
	}
	if cfg.AI.AutoRun {
		t.Errorf("AI.AutoRun: got true, want false")
	}
	if len(cfg.Auth.Scopes) != 7 {
		t.Errorf("Auth.Scopes length: got %d, want 7", len(cfg.Auth.Scopes))
	}
	if len(cfg.Auth.Scopes) > 0 && cfg.Auth.Scopes[0] != "DeviceManagementManagedDevices.Read.All" {
		t.Errorf("Auth.Scopes[0]: got %q, want %q", cfg.Auth.Scopes[0], "DeviceManagementManagedDevices.Read.All")
	}
}

func TestLoadConfig_MissingFile(t *testing.T) {
	setupTestDir(t)

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig returned error: %v", err)
	}
	if cfg == nil {
		t.Fatalf("LoadConfig returned nil config")
	}

	// Should have default values
	if cfg.AI.Endpoint != "http://localhost:11434" {
		t.Errorf("AI.Endpoint: got %q, want %q", cfg.AI.Endpoint, "http://localhost:11434")
	}
	if cfg.AI.Model != "llama3.2" {
		t.Errorf("AI.Model: got %q, want %q", cfg.AI.Model, "llama3.2")
	}
	if cfg.AI.Timeout != 60 {
		t.Errorf("AI.Timeout: got %d, want 60", cfg.AI.Timeout)
	}
	if !cfg.AI.Enabled {
		t.Errorf("AI.Enabled: got false, want true")
	}
	if len(cfg.Auth.Scopes) != 7 {
		t.Errorf("Auth.Scopes length: got %d, want 7", len(cfg.Auth.Scopes))
	}

	// Should have created config.json on disk
	path := filepath.Join(configDirOverride, "config.json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Errorf("config.json was not created in temp dir")
	}
}

func TestLoadConfig_ValidFileRoundtrip(t *testing.T) {
	setupTestDir(t)

	custom := &Config{
		AI: AIConfig{
			Enabled:  false,
			Endpoint: "http://custom:9999",
			Model:    "mistral",
			AutoRun:  true,
			Timeout:  120,
		},
		Auth: AuthConfig{
			Scopes: []string{"User.Read", "Mail.Read"},
		},
	}

	path := filepath.Join(configDirOverride, "config.json")
	if err := saveConfig(path, custom); err != nil {
		t.Fatalf("saveConfig failed: %v", err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig returned error: %v", err)
	}

	if cfg.AI.Enabled != false {
		t.Errorf("AI.Enabled: got true, want false")
	}
	if cfg.AI.Endpoint != "http://custom:9999" {
		t.Errorf("AI.Endpoint: got %q, want %q", cfg.AI.Endpoint, "http://custom:9999")
	}
	if cfg.AI.Model != "mistral" {
		t.Errorf("AI.Model: got %q, want %q", cfg.AI.Model, "mistral")
	}
	if cfg.AI.AutoRun != true {
		t.Errorf("AI.AutoRun: got false, want true")
	}
	if cfg.AI.Timeout != 120 {
		t.Errorf("AI.Timeout: got %d, want 120", cfg.AI.Timeout)
	}
	if len(cfg.Auth.Scopes) != 2 {
		t.Fatalf("Auth.Scopes length: got %d, want 2", len(cfg.Auth.Scopes))
	}
	if cfg.Auth.Scopes[0] != "User.Read" {
		t.Errorf("Auth.Scopes[0]: got %q, want %q", cfg.Auth.Scopes[0], "User.Read")
	}
	if cfg.Auth.Scopes[1] != "Mail.Read" {
		t.Errorf("Auth.Scopes[1]: got %q, want %q", cfg.Auth.Scopes[1], "Mail.Read")
	}
}

func TestLoadConfig_CorruptJSON(t *testing.T) {
	setupTestDir(t)

	path := filepath.Join(configDirOverride, "config.json")
	if err := os.WriteFile(path, []byte(`{not valid json!!!`), 0o644); err != nil {
		t.Fatalf("failed to write corrupt config: %v", err)
	}

	_, err := LoadConfig()
	if err == nil {
		t.Errorf("LoadConfig with corrupt JSON: got nil error, want non-nil")
	}
}

func TestLoadConfig_ZeroValueFieldsGetDefaults(t *testing.T) {
	setupTestDir(t)

	// Write a config with zero-value fields that should be filled with defaults
	sparse := &Config{
		AI: AIConfig{
			Enabled:  true,
			Endpoint: "",
			Model:    "",
			AutoRun:  false,
			Timeout:  0,
		},
		Auth: AuthConfig{
			Scopes: []string{},
		},
	}

	path := filepath.Join(configDirOverride, "config.json")
	if err := saveConfig(path, sparse); err != nil {
		t.Fatalf("saveConfig failed: %v", err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig returned error: %v", err)
	}

	if cfg.AI.Endpoint != "http://localhost:11434" {
		t.Errorf("AI.Endpoint: got %q, want default %q", cfg.AI.Endpoint, "http://localhost:11434")
	}
	if cfg.AI.Model != "llama3.2" {
		t.Errorf("AI.Model: got %q, want default %q", cfg.AI.Model, "llama3.2")
	}
	if cfg.AI.Timeout != 60 {
		t.Errorf("AI.Timeout: got %d, want default 60", cfg.AI.Timeout)
	}
	if len(cfg.Auth.Scopes) != 7 {
		t.Errorf("Auth.Scopes length: got %d, want default 7", len(cfg.Auth.Scopes))
	}
}

func TestSaveConfig_Roundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	original := &Config{
		AI: AIConfig{
			Enabled:  true,
			Endpoint: "http://test:1234",
			Model:    "phi3",
			AutoRun:  true,
			Timeout:  30,
		},
		Auth: AuthConfig{
			Scopes: []string{"Scope.One", "Scope.Two", "Scope.Three"},
		},
	}

	if err := saveConfig(path, original); err != nil {
		t.Fatalf("saveConfig failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read saved config: %v", err)
	}

	var loaded Config
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatalf("failed to unmarshal saved config: %v", err)
	}

	if loaded.AI.Enabled != original.AI.Enabled {
		t.Errorf("AI.Enabled: got %v, want %v", loaded.AI.Enabled, original.AI.Enabled)
	}
	if loaded.AI.Endpoint != original.AI.Endpoint {
		t.Errorf("AI.Endpoint: got %q, want %q", loaded.AI.Endpoint, original.AI.Endpoint)
	}
	if loaded.AI.Model != original.AI.Model {
		t.Errorf("AI.Model: got %q, want %q", loaded.AI.Model, original.AI.Model)
	}
	if loaded.AI.AutoRun != original.AI.AutoRun {
		t.Errorf("AI.AutoRun: got %v, want %v", loaded.AI.AutoRun, original.AI.AutoRun)
	}
	if loaded.AI.Timeout != original.AI.Timeout {
		t.Errorf("AI.Timeout: got %d, want %d", loaded.AI.Timeout, original.AI.Timeout)
	}
	if len(loaded.Auth.Scopes) != len(original.Auth.Scopes) {
		t.Fatalf("Auth.Scopes length: got %d, want %d", len(loaded.Auth.Scopes), len(original.Auth.Scopes))
	}
	for i, s := range original.Auth.Scopes {
		if loaded.Auth.Scopes[i] != s {
			t.Errorf("Auth.Scopes[%d]: got %q, want %q", i, loaded.Auth.Scopes[i], s)
		}
	}
}

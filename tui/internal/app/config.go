package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config holds application configuration loaded from ~/.intuneql/config.json.
type Config struct {
	AI   AIConfig   `json:"ai"`
	Auth AuthConfig `json:"auth"`
}

// AuthConfig holds settings for the authentication integration.
type AuthConfig struct {
	Scopes []string `json:"scopes"`
}

// AIConfig holds settings for the Ollama AI integration.
type AIConfig struct {
	Enabled  bool   `json:"enabled"`
	Endpoint string `json:"endpoint"`
	Model    string `json:"model"`
	AutoRun  bool   `json:"autoRun"`
	Timeout  int    `json:"timeout"`
}

// DefaultConfig returns a Config with sensible defaults per Section 15a.
func DefaultConfig() *Config {
	return &Config{
		AI: AIConfig{
			Enabled:  true,
			Endpoint: "http://localhost:11434",
			Model:    "llama3.2",
			AutoRun:  false,
			Timeout:  60,
		},
		Auth: AuthConfig{
			Scopes: []string{
				"DeviceManagementManagedDevices.Read.All",
				"DeviceManagementManagedDevices.ReadWrite.All",
				"DeviceManagementManagedDevices.PrivilegedOperations.All",
				"DeviceManagementConfiguration.Read.All",
				"DeviceManagementApps.Read.All",
				"DeviceManagementServiceConfig.Read.All",
				"DeviceManagementRBAC.Read.All",
			},
		},
	}
}

// configDirOverride, if non-empty, overrides the default config directory
// (~/.intuneql). Used for testing.
var configDirOverride string

// configDir returns the path to ~/.intuneql/, creating it if needed.
func configDir() (string, error) {
	if configDirOverride != "" {
		if err := os.MkdirAll(configDirOverride, 0o755); err != nil {
			return "", fmt.Errorf("cannot create config directory %s: %w", configDirOverride, err)
		}
		return configDirOverride, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}
	dir := filepath.Join(home, ".intuneql")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("cannot create config directory %s: %w", dir, err)
	}
	return dir, nil
}

// LoadConfig reads ~/.intuneql/config.json. If the file does not exist,
// it creates one with default values and returns the defaults.
func LoadConfig() (*Config, error) {
	dir, err := configDir()
	if err != nil {
		return DefaultConfig(), nil
	}

	path := filepath.Join(dir, "config.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			cfg := DefaultConfig()
			if writeErr := saveConfig(path, cfg); writeErr != nil {
				// Non-fatal: return defaults even if we can't persist
				return cfg, nil
			}
			return cfg, nil
		}
		return nil, fmt.Errorf("cannot read config file %s: %w", path, err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("cannot parse config file %s: %w", path, err)
	}

	// Apply defaults for any zero-value fields
	if cfg.AI.Endpoint == "" {
		cfg.AI.Endpoint = "http://localhost:11434"
	}
	if cfg.AI.Model == "" {
		cfg.AI.Model = "llama3.2"
	}
	if cfg.AI.Timeout == 0 {
		cfg.AI.Timeout = 60
	}
	if len(cfg.Auth.Scopes) == 0 {
		defaults := DefaultConfig()
		cfg.Auth.Scopes = defaults.Auth.Scopes
	}

	return &cfg, nil
}

// saveConfig writes the config to disk as formatted JSON.
func saveConfig(path string, cfg *Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

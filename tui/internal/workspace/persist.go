package workspace

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// WorkspaceDir, if non-empty, overrides the default workspace directory
// (~/.intuneql). Useful for testing.
var WorkspaceDir string

// workspaceFile is the on-disk format for persisted workspace state.
// Only tabs and query states are saved; results are not persisted.
type workspaceFile struct {
	Tabs      []Tab `json:"tabs"`
	ActiveIdx int   `json:"activeIdx"`
}

// workspacePath returns the path to the workspace persistence file.
func workspacePath() (string, error) {
	if WorkspaceDir != "" {
		return filepath.Join(WorkspaceDir, "workspace.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}
	return filepath.Join(home, ".intuneql", "workspace.json"), nil
}

// SaveWorkspace persists the current workspace state to ~/.intuneql/workspace.json.
// Only tab metadata and query states are saved; results are excluded.
func SaveWorkspace(m *Manager) error {
	if m == nil {
		return fmt.Errorf("nil manager")
	}

	path, err := workspacePath()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("cannot create directory %s: %w", dir, err)
	}

	wf := workspaceFile{
		Tabs:      m.Tabs,
		ActiveIdx: m.ActiveIdx,
	}

	data, err := json.MarshalIndent(wf, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot marshal workspace: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("cannot write workspace file: %w", err)
	}

	return nil
}

// LoadWorkspace loads the workspace from ~/.intuneql/workspace.json.
// If the file doesn't exist, a new Manager with a single default tab is returned.
func LoadWorkspace() (*Manager, error) {
	path, err := workspacePath()
	if err != nil {
		return NewManager(), nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return NewManager(), nil
		}
		return nil, fmt.Errorf("cannot read workspace file: %w", err)
	}

	var wf workspaceFile
	if err := json.Unmarshal(data, &wf); err != nil {
		// If the file is corrupted, start fresh
		return NewManager(), nil
	}

	if len(wf.Tabs) == 0 {
		return NewManager(), nil
	}

	m := &Manager{
		Tabs:      wf.Tabs,
		ActiveIdx: wf.ActiveIdx,
	}

	// Validate active index bounds
	if m.ActiveIdx < 0 || m.ActiveIdx >= len(m.Tabs) {
		m.ActiveIdx = 0
	}

	return m, nil
}

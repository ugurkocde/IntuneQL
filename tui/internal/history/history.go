package history

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/ugurkocde/IntuneQL/internal/query"
)

// historyDir can be overridden in tests to use a temp directory.
var historyDir string

// Entry represents a single query execution record.
type Entry struct {
	ID         string      `json:"id"`
	Resource   string      `json:"resource"`
	QueryState query.State `json:"queryState"`
	RowCount   int         `json:"rowCount"`
	ExecutedAt time.Time   `json:"executedAt"`
	Duration   string      `json:"duration"`
}

// History holds all history entries.
type History struct {
	Entries []Entry `json:"entries"`
}

// HistoryUpdatedMsg is sent after any history mutation completes.
type HistoryUpdatedMsg struct{ Error error }

// maxEntries is the maximum number of history entries to keep.
const maxEntries = 100

// historyPath returns the path to the history persistence file.
func historyPath() (string, error) {
	if historyDir != "" {
		return filepath.Join(historyDir, "history.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}
	return filepath.Join(home, ".intuneql", "history.json"), nil
}

// Load reads history from ~/.intuneql/history.json.
// If the file does not exist, an empty History is returned.
func Load() (*History, error) {
	path, err := historyPath()
	if err != nil {
		return &History{}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &History{}, nil
		}
		return nil, fmt.Errorf("cannot read history file: %w", err)
	}

	var h History
	if err := json.Unmarshal(data, &h); err != nil {
		// If the file is corrupted, start fresh.
		return &History{}, nil
	}

	return &h, nil
}

// Save writes the history to ~/.intuneql/history.json.
func Save(h *History) error {
	path, err := historyPath()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("cannot create directory %s: %w", dir, err)
	}

	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot marshal history: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("cannot write history file: %w", err)
	}

	return nil
}

// AppendEntry loads existing history, prepends the new entry, trims to
// maxEntries, and saves. Returns a HistoryUpdatedMsg via a tea.Cmd.
func AppendEntry(entry Entry) tea.Cmd {
	return func() tea.Msg {
		h, err := Load()
		if err != nil {
			return HistoryUpdatedMsg{Error: err}
		}

		// Prepend the new entry (most recent first).
		h.Entries = append([]Entry{entry}, h.Entries...)

		// Trim to maxEntries.
		if len(h.Entries) > maxEntries {
			h.Entries = h.Entries[:maxEntries]
		}

		if err := Save(h); err != nil {
			return HistoryUpdatedMsg{Error: err}
		}

		return HistoryUpdatedMsg{}
	}
}

// DeleteEntry removes the entry with the given ID and saves.
func DeleteEntry(id string) tea.Cmd {
	return func() tea.Msg {
		h, err := Load()
		if err != nil {
			return HistoryUpdatedMsg{Error: err}
		}

		filtered := make([]Entry, 0, len(h.Entries))
		for _, e := range h.Entries {
			if e.ID != id {
				filtered = append(filtered, e)
			}
		}
		h.Entries = filtered

		if err := Save(h); err != nil {
			return HistoryUpdatedMsg{Error: err}
		}

		return HistoryUpdatedMsg{}
	}
}

// DeleteAll clears all history entries and saves.
func DeleteAll() tea.Cmd {
	return func() tea.Msg {
		h := &History{}
		if err := Save(h); err != nil {
			return HistoryUpdatedMsg{Error: err}
		}
		return HistoryUpdatedMsg{}
	}
}

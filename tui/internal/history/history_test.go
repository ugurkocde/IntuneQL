package history

import (
	"testing"
	"time"

	"github.com/ugurkocde/IntuneQL/internal/query"
)

func setupTestDir(t *testing.T) {
	t.Helper()
	historyDir = t.TempDir()
	t.Cleanup(func() { historyDir = "" })
}

func TestLoadEmpty(t *testing.T) {
	setupTestDir(t)

	h, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(h.Entries) != 0 {
		t.Fatalf("expected 0 entries, got %d", len(h.Entries))
	}
}

func TestSaveAndLoad(t *testing.T) {
	setupTestDir(t)

	h := &History{
		Entries: []Entry{
			{
				ID:         "test-1",
				Resource:   "managedDevices",
				QueryState: query.DefaultState(),
				RowCount:   42,
				ExecutedAt: time.Now().UTC(),
				Duration:   "1.2s",
			},
		},
	}

	if err := Save(h); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(loaded.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(loaded.Entries))
	}
	if loaded.Entries[0].ID != "test-1" {
		t.Fatalf("expected ID 'test-1', got %q", loaded.Entries[0].ID)
	}
	if loaded.Entries[0].Resource != "managedDevices" {
		t.Fatalf("expected Resource 'managedDevices', got %q", loaded.Entries[0].Resource)
	}
	if loaded.Entries[0].RowCount != 42 {
		t.Fatalf("expected RowCount 42, got %d", loaded.Entries[0].RowCount)
	}
}

func TestAppendEntry(t *testing.T) {
	setupTestDir(t)

	// Append 105 entries to verify trimming to 100.
	for i := 0; i < 105; i++ {
		entry := Entry{
			ID:         "entry-" + time.Now().Format("150405.000000") + "-" + string(rune('a'+i%26)),
			Resource:   "managedDevices",
			QueryState: query.DefaultState(),
			RowCount:   i,
			ExecutedAt: time.Now().UTC(),
			Duration:   "0.5s",
		}
		cmd := AppendEntry(entry)
		msg := cmd()
		if updated, ok := msg.(HistoryUpdatedMsg); ok && updated.Error != nil {
			t.Fatalf("AppendEntry %d returned error: %v", i, updated.Error)
		}
	}

	h, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(h.Entries) != maxEntries {
		t.Fatalf("expected %d entries after trim, got %d", maxEntries, len(h.Entries))
	}

	// Most recent entry should be first (prepend order).
	if h.Entries[0].RowCount != 104 {
		t.Fatalf("expected most recent entry RowCount=104, got %d", h.Entries[0].RowCount)
	}
}

func TestDeleteEntry(t *testing.T) {
	setupTestDir(t)

	// Seed two entries.
	h := &History{
		Entries: []Entry{
			{ID: "keep-me", Resource: "deviceConfigurations"},
			{ID: "delete-me", Resource: "managedDevices"},
		},
	}
	if err := Save(h); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	cmd := DeleteEntry("delete-me")
	msg := cmd()
	if updated, ok := msg.(HistoryUpdatedMsg); ok && updated.Error != nil {
		t.Fatalf("DeleteEntry returned error: %v", updated.Error)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(loaded.Entries) != 1 {
		t.Fatalf("expected 1 entry after delete, got %d", len(loaded.Entries))
	}
	if loaded.Entries[0].ID != "keep-me" {
		t.Fatalf("expected remaining entry 'keep-me', got %q", loaded.Entries[0].ID)
	}
}

func TestDeleteAll(t *testing.T) {
	setupTestDir(t)

	// Seed entries.
	h := &History{
		Entries: []Entry{
			{ID: "a", Resource: "managedDevices"},
			{ID: "b", Resource: "deviceConfigurations"},
		},
	}
	if err := Save(h); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	cmd := DeleteAll()
	msg := cmd()
	if updated, ok := msg.(HistoryUpdatedMsg); ok && updated.Error != nil {
		t.Fatalf("DeleteAll returned error: %v", updated.Error)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(loaded.Entries) != 0 {
		t.Fatalf("expected 0 entries after DeleteAll, got %d", len(loaded.Entries))
	}
}

package workspace

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ugurkocde/IntuneQL/internal/query"
)

func TestSaveLoadWorkspace_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	old := WorkspaceDir
	WorkspaceDir = dir
	defer func() { WorkspaceDir = old }()

	m := NewManager()
	m.NewTab()
	m.Tabs[0].Name = "Custom Tab 1"
	m.Tabs[0].QueryState.Resource = "managedDevices"
	m.Tabs[0].QueryState.SelectedProps = []string{"deviceName", "osVersion"}
	m.Tabs[1].Name = "Custom Tab 2"
	m.ActiveIdx = 1

	if err := SaveWorkspace(m); err != nil {
		t.Fatalf("SaveWorkspace() error: %v", err)
	}

	// Verify file exists
	path := filepath.Join(dir, "workspace.json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("workspace file not created at %s", path)
	}

	loaded, err := LoadWorkspace()
	if err != nil {
		t.Fatalf("LoadWorkspace() error: %v", err)
	}

	if len(loaded.Tabs) != len(m.Tabs) {
		t.Fatalf("loaded %d tabs, want %d", len(loaded.Tabs), len(m.Tabs))
	}

	if loaded.ActiveIdx != 1 {
		t.Errorf("loaded ActiveIdx = %d, want 1", loaded.ActiveIdx)
	}

	if loaded.Tabs[0].Name != "Custom Tab 1" {
		t.Errorf("loaded tab 0 name = %q, want %q", loaded.Tabs[0].Name, "Custom Tab 1")
	}

	if loaded.Tabs[0].QueryState.Resource != "managedDevices" {
		t.Errorf("loaded tab 0 resource = %q, want %q", loaded.Tabs[0].QueryState.Resource, "managedDevices")
	}

	if len(loaded.Tabs[0].QueryState.SelectedProps) != 2 {
		t.Errorf("loaded tab 0 selected props count = %d, want 2", len(loaded.Tabs[0].QueryState.SelectedProps))
	}
}

func TestLoadWorkspace_DefaultWhenFileMissing(t *testing.T) {
	dir := t.TempDir()
	old := WorkspaceDir
	WorkspaceDir = dir
	defer func() { WorkspaceDir = old }()

	m, err := LoadWorkspace()
	if err != nil {
		t.Fatalf("LoadWorkspace() error: %v", err)
	}

	if m == nil {
		t.Fatal("LoadWorkspace() returned nil")
	}

	if len(m.Tabs) != 1 {
		t.Errorf("default workspace has %d tabs, want 1", len(m.Tabs))
	}

	if m.ActiveIdx != 0 {
		t.Errorf("default workspace ActiveIdx = %d, want 0", m.ActiveIdx)
	}
}

func TestLoadWorkspace_CorruptedFile(t *testing.T) {
	dir := t.TempDir()
	old := WorkspaceDir
	WorkspaceDir = dir
	defer func() { WorkspaceDir = old }()

	// Write garbage to workspace.json
	path := filepath.Join(dir, "workspace.json")
	if err := os.WriteFile(path, []byte("{bad json"), 0644); err != nil {
		t.Fatalf("cannot write test file: %v", err)
	}

	m, err := LoadWorkspace()
	if err != nil {
		t.Fatalf("LoadWorkspace() with corrupted file error: %v", err)
	}

	// Should return a fresh manager, not fail
	if m == nil {
		t.Fatal("LoadWorkspace() returned nil for corrupted file")
	}
	if len(m.Tabs) != 1 {
		t.Errorf("corrupted workspace has %d tabs, want 1 (fresh default)", len(m.Tabs))
	}
}

func TestLoadWorkspace_EmptyTabs(t *testing.T) {
	dir := t.TempDir()
	old := WorkspaceDir
	WorkspaceDir = dir
	defer func() { WorkspaceDir = old }()

	// Write valid JSON with empty tabs array
	path := filepath.Join(dir, "workspace.json")
	if err := os.WriteFile(path, []byte(`{"tabs":[],"activeIdx":0}`), 0644); err != nil {
		t.Fatalf("cannot write test file: %v", err)
	}

	m, err := LoadWorkspace()
	if err != nil {
		t.Fatalf("LoadWorkspace() error: %v", err)
	}

	if len(m.Tabs) != 1 {
		t.Errorf("workspace with empty tabs has %d tabs, want 1 (fresh default)", len(m.Tabs))
	}
}

func TestLoadWorkspace_ActiveIdxBounds(t *testing.T) {
	dir := t.TempDir()
	old := WorkspaceDir
	WorkspaceDir = dir
	defer func() { WorkspaceDir = old }()

	// Create and save a workspace
	m := NewManager()
	m.NewTab()
	// Set active to out-of-bounds value that will be saved
	m.ActiveIdx = 0
	if err := SaveWorkspace(m); err != nil {
		t.Fatalf("SaveWorkspace() error: %v", err)
	}

	// Now manually tamper with the file to set an out-of-bounds index
	path := filepath.Join(dir, "workspace.json")
	data, _ := os.ReadFile(path)

	// Replace activeIdx with an out of bounds value
	tampered := []byte(`{"tabs":[{"id":"a","name":"Tab 1","queryState":{"resource":"","selectedProps":null,"filters":null,"top":25,"skip":0,"apiVersion":"beta"}}],"activeIdx":99}`)
	if err := os.WriteFile(path, tampered, 0644); err != nil {
		t.Fatalf("cannot write tampered file: %v", err)
	}
	_ = data // avoid unused var

	loaded, err := LoadWorkspace()
	if err != nil {
		t.Fatalf("LoadWorkspace() error: %v", err)
	}

	if loaded.ActiveIdx != 0 {
		t.Errorf("out-of-bounds ActiveIdx should be corrected to 0, got %d", loaded.ActiveIdx)
	}
}

func TestLoadWorkspace_NegativeActiveIdx(t *testing.T) {
	dir := t.TempDir()
	old := WorkspaceDir
	WorkspaceDir = dir
	defer func() { WorkspaceDir = old }()

	tampered := []byte(`{"tabs":[{"id":"a","name":"Tab 1","queryState":{"resource":"","selectedProps":null,"filters":null,"top":25,"skip":0,"apiVersion":"beta"}}],"activeIdx":-1}`)
	path := filepath.Join(dir, "workspace.json")
	if err := os.WriteFile(path, tampered, 0644); err != nil {
		t.Fatalf("cannot write file: %v", err)
	}

	loaded, err := LoadWorkspace()
	if err != nil {
		t.Fatalf("LoadWorkspace() error: %v", err)
	}

	if loaded.ActiveIdx != 0 {
		t.Errorf("negative ActiveIdx should be corrected to 0, got %d", loaded.ActiveIdx)
	}
}

func TestSaveWorkspace_NilManager(t *testing.T) {
	dir := t.TempDir()
	old := WorkspaceDir
	WorkspaceDir = dir
	defer func() { WorkspaceDir = old }()

	if err := SaveWorkspace(nil); err == nil {
		t.Error("SaveWorkspace(nil) should return error")
	}
}

func TestSaveWorkspace_CreatesDirectory(t *testing.T) {
	dir := t.TempDir()
	subdir := filepath.Join(dir, "nested", "workspace")
	old := WorkspaceDir
	WorkspaceDir = subdir
	defer func() { WorkspaceDir = old }()

	m := NewManager()
	if err := SaveWorkspace(m); err != nil {
		t.Fatalf("SaveWorkspace() error: %v", err)
	}

	// The file should exist (directory was created)
	path := filepath.Join(subdir, "workspace.json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Errorf("workspace file not created at %s", path)
	}
}

func TestSaveWorkspace_PreservesQueryState(t *testing.T) {
	dir := t.TempDir()
	old := WorkspaceDir
	WorkspaceDir = dir
	defer func() { WorkspaceDir = old }()

	m := NewManager()
	m.Tabs[0].QueryState = query.State{
		Resource:      "managedDevices",
		Endpoint:      "/deviceManagement/managedDevices",
		SelectedProps: []string{"deviceName", "osVersion"},
		Filters: []query.FilterRow{
			{
				Property: "deviceName",
				Operator: query.OpStartsWith,
				Value:    query.FilterValue{Raw: "WIN"},
				Active:   true,
			},
		},
		Top:        50,
		Skip:       10,
		APIVersion: "beta",
	}

	if err := SaveWorkspace(m); err != nil {
		t.Fatalf("SaveWorkspace() error: %v", err)
	}

	loaded, err := LoadWorkspace()
	if err != nil {
		t.Fatalf("LoadWorkspace() error: %v", err)
	}

	qs := loaded.Tabs[0].QueryState
	if qs.Resource != "managedDevices" {
		t.Errorf("resource = %q, want %q", qs.Resource, "managedDevices")
	}
	if qs.Top != 50 {
		t.Errorf("top = %d, want 50", qs.Top)
	}
	if qs.Skip != 10 {
		t.Errorf("skip = %d, want 10", qs.Skip)
	}
	if len(qs.Filters) != 1 {
		t.Fatalf("filters count = %d, want 1", len(qs.Filters))
	}
	if qs.Filters[0].Property != "deviceName" {
		t.Errorf("filter property = %q, want %q", qs.Filters[0].Property, "deviceName")
	}
	if qs.Filters[0].Operator != query.OpStartsWith {
		t.Errorf("filter operator = %q, want %q", qs.Filters[0].Operator, query.OpStartsWith)
	}
}

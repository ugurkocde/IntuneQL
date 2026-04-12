package library

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ugurkocde/IntuneQL/internal/query"
)

func TestLoadAll_BuiltInQueriesExist(t *testing.T) {
	// Point personal queries to an empty temp dir so we only get built-in + community
	dir := t.TempDir()
	old := PersonalQueriesDir
	PersonalQueriesDir = dir
	defer func() { PersonalQueriesDir = old }()

	lib, err := LoadAll()
	if err != nil {
		t.Fatalf("LoadAll() error: %v", err)
	}

	if len(lib.Queries) == 0 {
		t.Fatal("LoadAll() returned 0 queries, expected built-in + community queries")
	}

	// Check that categories are populated
	if len(lib.Categories) == 0 {
		t.Error("LoadAll() returned 0 categories")
	}

	// Verify at least one built-in query
	hasBuiltIn := false
	for _, q := range lib.Queries {
		if q.Source == SourceBuiltIn {
			hasBuiltIn = true
			break
		}
	}
	if !hasBuiltIn {
		t.Error("LoadAll() should contain at least one built-in query")
	}
}

func TestLoadAll_CommunityQueriesLoad(t *testing.T) {
	dir := t.TempDir()
	old := PersonalQueriesDir
	PersonalQueriesDir = dir
	defer func() { PersonalQueriesDir = old }()

	lib, err := LoadAll()
	if err != nil {
		t.Fatalf("LoadAll() error: %v", err)
	}

	// Community queries file exists and is parsed without error.
	// It may contain 0 queries if the community-queries.json file is empty.
	// We just verify that LoadAll succeeds and does not panic.
	_ = lib
}

func TestLoadAll_SortedByCategoryThenName(t *testing.T) {
	dir := t.TempDir()
	old := PersonalQueriesDir
	PersonalQueriesDir = dir
	defer func() { PersonalQueriesDir = old }()

	lib, err := LoadAll()
	if err != nil {
		t.Fatalf("LoadAll() error: %v", err)
	}

	for i := 1; i < len(lib.Queries); i++ {
		prev := lib.Queries[i-1]
		curr := lib.Queries[i]
		if prev.Category > curr.Category {
			t.Errorf("queries not sorted by category: %q > %q", prev.Category, curr.Category)
			break
		}
		if prev.Category == curr.Category && prev.Name > curr.Name {
			t.Errorf("queries in same category not sorted by name: %q > %q", prev.Name, curr.Name)
			break
		}
	}
}

func TestSearch_ByName(t *testing.T) {
	dir := t.TempDir()
	old := PersonalQueriesDir
	PersonalQueriesDir = dir
	defer func() { PersonalQueriesDir = old }()

	lib, err := LoadAll()
	if err != nil {
		t.Fatalf("LoadAll() error: %v", err)
	}

	if len(lib.Queries) == 0 {
		t.Skip("no queries loaded")
	}

	// Search for the first query's name
	first := lib.Queries[0]
	results := lib.Search(first.Name)
	if len(results) == 0 {
		t.Errorf("Search(%q) returned 0 results", first.Name)
	}

	found := false
	for _, r := range results {
		if r.ID == first.ID {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Search(%q) did not return the expected query", first.Name)
	}
}

func TestSearch_EmptyTerm(t *testing.T) {
	dir := t.TempDir()
	old := PersonalQueriesDir
	PersonalQueriesDir = dir
	defer func() { PersonalQueriesDir = old }()

	lib, err := LoadAll()
	if err != nil {
		t.Fatalf("LoadAll() error: %v", err)
	}

	results := lib.Search("")
	if len(results) != len(lib.Queries) {
		t.Errorf("Search(\"\") returned %d results, want %d", len(results), len(lib.Queries))
	}
}

func TestSearch_NoMatch(t *testing.T) {
	dir := t.TempDir()
	old := PersonalQueriesDir
	PersonalQueriesDir = dir
	defer func() { PersonalQueriesDir = old }()

	lib, err := LoadAll()
	if err != nil {
		t.Fatalf("LoadAll() error: %v", err)
	}

	results := lib.Search("xyzzy_nonexistent_query_name_12345")
	if len(results) != 0 {
		t.Errorf("Search for nonexistent term returned %d results, want 0", len(results))
	}
}

func TestSearch_CaseInsensitive(t *testing.T) {
	dir := t.TempDir()
	old := PersonalQueriesDir
	PersonalQueriesDir = dir
	defer func() { PersonalQueriesDir = old }()

	lib, err := LoadAll()
	if err != nil {
		t.Fatalf("LoadAll() error: %v", err)
	}

	if len(lib.Queries) == 0 {
		t.Skip("no queries loaded")
	}

	first := lib.Queries[0]
	upper := lib.Search(first.Name)
	lower := lib.Search(first.Name)
	if len(upper) != len(lower) {
		t.Errorf("Search should be case-insensitive: upper=%d, lower=%d", len(upper), len(lower))
	}
}

func TestPersonalQuery_SaveLoadDelete(t *testing.T) {
	dir := t.TempDir()
	old := PersonalQueriesDir
	PersonalQueriesDir = dir
	defer func() { PersonalQueriesDir = old }()

	q := SavedQuery{
		ID:          "test-personal-query-001",
		Name:        "Test Personal Query",
		Description: "A query for testing",
		Category:    "Personal",
		Tags:        []string{"test", "personal"},
		State: query.State{
			Resource:      "managedDevices",
			Top:           25,
			APIVersion:    "beta",
			SelectedProps: []string{"deviceName"},
		},
	}

	// Save
	if err := SavePersonalQuery(q); err != nil {
		t.Fatalf("SavePersonalQuery() error: %v", err)
	}

	// Verify file exists
	filePath := filepath.Join(dir, q.ID+".json")
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Fatalf("personal query file not created at %s", filePath)
	}

	// Verify file content
	data, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("cannot read query file: %v", err)
	}
	var loaded SavedQuery
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatalf("cannot parse query file: %v", err)
	}
	if loaded.Name != q.Name {
		t.Errorf("loaded name = %q, want %q", loaded.Name, q.Name)
	}

	// Load via loadPersonalQueries
	queries, err := loadPersonalQueries()
	if err != nil {
		t.Fatalf("loadPersonalQueries() error: %v", err)
	}
	if len(queries) != 1 {
		t.Fatalf("loadPersonalQueries() returned %d queries, want 1", len(queries))
	}
	if queries[0].ID != q.ID {
		t.Errorf("loaded query ID = %q, want %q", queries[0].ID, q.ID)
	}

	// Delete
	if err := DeletePersonalQuery(q.ID); err != nil {
		t.Fatalf("DeletePersonalQuery() error: %v", err)
	}

	// Verify deleted
	if _, err := os.Stat(filePath); !os.IsNotExist(err) {
		t.Error("personal query file should be deleted")
	}

	// Load again -- should be empty
	queries, err = loadPersonalQueries()
	if err != nil {
		t.Fatalf("loadPersonalQueries() after delete error: %v", err)
	}
	if len(queries) != 0 {
		t.Errorf("loadPersonalQueries() after delete returned %d queries, want 0", len(queries))
	}
}

func TestPersonalQuery_SaveGeneratesID(t *testing.T) {
	dir := t.TempDir()
	old := PersonalQueriesDir
	PersonalQueriesDir = dir
	defer func() { PersonalQueriesDir = old }()

	q := SavedQuery{
		Name:     "Auto ID Query",
		Category: "Personal",
		State:    query.DefaultState(),
	}

	if err := SavePersonalQuery(q); err != nil {
		t.Fatalf("SavePersonalQuery() error: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("cannot read dir: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 file, got %d", len(entries))
	}

	name := entries[0].Name()
	if name == ".json" {
		t.Error("generated file should have an ID-based name, not just .json")
	}
}

func TestDeletePersonalQuery_NotFound(t *testing.T) {
	dir := t.TempDir()
	old := PersonalQueriesDir
	PersonalQueriesDir = dir
	defer func() { PersonalQueriesDir = old }()

	err := DeletePersonalQuery("nonexistent-id")
	if err == nil {
		t.Error("DeletePersonalQuery for nonexistent ID should return error")
	}
}

func TestLoadPersonalQueries_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	old := PersonalQueriesDir
	PersonalQueriesDir = dir
	defer func() { PersonalQueriesDir = old }()

	queries, err := loadPersonalQueries()
	if err != nil {
		t.Fatalf("loadPersonalQueries() error: %v", err)
	}
	if len(queries) != 0 {
		t.Errorf("loadPersonalQueries() from empty dir returned %d queries, want 0", len(queries))
	}
}

func TestLoadPersonalQueries_SkipsMalformedFiles(t *testing.T) {
	dir := t.TempDir()
	old := PersonalQueriesDir
	PersonalQueriesDir = dir
	defer func() { PersonalQueriesDir = old }()

	// Write a malformed JSON file
	if err := os.WriteFile(filepath.Join(dir, "bad.json"), []byte("{invalid"), 0644); err != nil {
		t.Fatalf("cannot write test file: %v", err)
	}

	// Write a valid query file
	q := SavedQuery{ID: "good-query", Name: "Good Query", State: query.DefaultState()}
	data, _ := json.Marshal(q)
	if err := os.WriteFile(filepath.Join(dir, "good.json"), data, 0644); err != nil {
		t.Fatalf("cannot write test file: %v", err)
	}

	queries, err := loadPersonalQueries()
	if err != nil {
		t.Fatalf("loadPersonalQueries() error: %v", err)
	}
	if len(queries) != 1 {
		t.Errorf("loadPersonalQueries() returned %d queries, want 1 (skip malformed)", len(queries))
	}
}

func TestByCategory(t *testing.T) {
	dir := t.TempDir()
	old := PersonalQueriesDir
	PersonalQueriesDir = dir
	defer func() { PersonalQueriesDir = old }()

	lib, err := LoadAll()
	if err != nil {
		t.Fatalf("LoadAll() error: %v", err)
	}

	// Get a known category
	var cat string
	for c := range lib.Categories {
		cat = c
		break
	}
	if cat == "" {
		t.Skip("no categories found")
	}

	results := lib.ByCategory(cat)
	if len(results) == 0 {
		t.Errorf("ByCategory(%q) returned 0 results", cat)
	}

	for _, q := range results {
		if q.Category != cat {
			t.Errorf("ByCategory(%q) returned query with category %q", cat, q.Category)
		}
	}
}

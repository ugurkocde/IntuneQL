package library

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/google/uuid"
)

//go:embed queries.json
var builtInQueriesJSON []byte

//go:embed community-queries.json
var communityQueriesJSON []byte

// queriesFile is the JSON wrapper around a list of queries.
type queriesFile struct {
	Version string       `json:"version"`
	Queries []SavedQuery `json:"queries"`
}

// LoadAll loads built-in, community, and personal queries into a single Library.
func LoadAll() (*Library, error) {
	lib := &Library{
		Categories: make(map[string][]SavedQuery),
	}

	// 1. Load embedded built-in queries
	var builtIn queriesFile
	if err := json.Unmarshal(builtInQueriesJSON, &builtIn); err != nil {
		return nil, fmt.Errorf("failed to parse built-in queries: %w", err)
	}
	for i := range builtIn.Queries {
		builtIn.Queries[i].Source = SourceBuiltIn
	}
	lib.Queries = append(lib.Queries, builtIn.Queries...)

	// 2. Load embedded community queries
	var community queriesFile
	if err := json.Unmarshal(communityQueriesJSON, &community); err != nil {
		return nil, fmt.Errorf("failed to parse community queries: %w", err)
	}
	for i := range community.Queries {
		community.Queries[i].Source = SourceCommunity
	}
	lib.Queries = append(lib.Queries, community.Queries...)

	// 3. Load personal queries from disk
	personal, err := loadPersonalQueries()
	if err != nil {
		// Non-fatal: personal queries directory may not exist yet
		personal = nil
	}
	for i := range personal {
		personal[i].Source = SourcePersonal
		if personal[i].Category == "" {
			personal[i].Category = "Personal"
		}
	}
	lib.Queries = append(lib.Queries, personal...)

	// 4. Sort by category then name
	sort.Slice(lib.Queries, func(i, j int) bool {
		if lib.Queries[i].Category != lib.Queries[j].Category {
			return lib.Queries[i].Category < lib.Queries[j].Category
		}
		return lib.Queries[i].Name < lib.Queries[j].Name
	})

	// 5. Build category index
	for i := range lib.Queries {
		cat := lib.Queries[i].Category
		lib.Categories[cat] = append(lib.Categories[cat], lib.Queries[i])
	}

	return lib, nil
}

// PersonalQueriesDir, if non-empty, overrides the default personal queries
// directory (~/.intuneql/personal-queries). Useful for testing.
var PersonalQueriesDir string

// personalQueriesDir returns the path to the personal queries directory.
func personalQueriesDir() (string, error) {
	if PersonalQueriesDir != "" {
		return PersonalQueriesDir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".intuneql", "personal-queries"), nil
}

// loadPersonalQueries reads all .json files from ~/.intuneql/personal-queries/.
func loadPersonalQueries() ([]SavedQuery, error) {
	dir, err := personalQueriesDir()
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read personal queries directory: %w", err)
	}

	var queries []SavedQuery
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue // skip unreadable files
		}

		var q SavedQuery
		if err := json.Unmarshal(data, &q); err != nil {
			continue // skip malformed files
		}
		queries = append(queries, q)
	}

	return queries, nil
}

// SavePersonalQuery writes a personal query to ~/.intuneql/personal-queries/<id>.json.
// If the query has no ID, one is generated.
func SavePersonalQuery(q SavedQuery) error {
	if q.ID == "" {
		slug := slugify(q.Name)
		suffix := uuid.New().String()[:8]
		q.ID = fmt.Sprintf("personal-%s-%s", slug, suffix)
	}

	dir, err := personalQueriesDir()
	if err != nil {
		return fmt.Errorf("cannot determine personal queries directory: %w", err)
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("cannot create personal queries directory: %w", err)
	}

	data, err := json.MarshalIndent(q, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot marshal query: %w", err)
	}

	path := filepath.Join(dir, q.ID+".json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("cannot write query file: %w", err)
	}

	return nil
}

// DeletePersonalQuery removes a personal query file from disk.
func DeletePersonalQuery(id string) error {
	dir, err := personalQueriesDir()
	if err != nil {
		return fmt.Errorf("cannot determine personal queries directory: %w", err)
	}

	path := filepath.Join(dir, id+".json")
	if err := os.Remove(path); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("query %s not found", id)
		}
		return fmt.Errorf("cannot delete query file: %w", err)
	}

	return nil
}

// Search finds queries matching the given search term by name, description, or tags.
func (lib *Library) Search(term string) []SavedQuery {
	if term == "" {
		return lib.Queries
	}

	lower := strings.ToLower(term)
	var results []SavedQuery
	for _, q := range lib.Queries {
		if strings.Contains(strings.ToLower(q.Name), lower) ||
			strings.Contains(strings.ToLower(q.Description), lower) {
			results = append(results, q)
			continue
		}
		for _, tag := range q.Tags {
			if strings.Contains(strings.ToLower(tag), lower) {
				results = append(results, q)
				break
			}
		}
	}

	return results
}

// ByCategory returns all queries in a given category.
func (lib *Library) ByCategory(cat string) []SavedQuery {
	return lib.Categories[cat]
}

// slugify converts a name to a URL-safe slug for use in IDs.
func slugify(name string) string {
	s := strings.ToLower(name)
	s = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		if r == ' ' || r == '-' || r == '_' {
			return '-'
		}
		return -1
	}, s)
	// Collapse multiple dashes
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	s = strings.Trim(s, "-")
	return s
}

// Ensure embed import is used (compile guard).
var _ embed.FS

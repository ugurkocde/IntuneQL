package schema

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
)

//go:embed intune-schema.json
var schemaJSON []byte

// LoadSchema parses the embedded schema JSON and returns the Schema.
func LoadSchema() (*Schema, error) {
	var s Schema
	if err := json.Unmarshal(schemaJSON, &s); err != nil {
		return nil, fmt.Errorf("failed to parse embedded schema: %w", err)
	}
	return &s, nil
}

// FindResource returns the resource with the given ID, or nil if not found.
func (s *Schema) FindResource(id string) *Resource {
	for i := range s.Resources {
		if s.Resources[i].ID == id {
			return &s.Resources[i]
		}
	}
	return nil
}

// ResourcesByCategory groups resources by their category.
func (s *Schema) ResourcesByCategory() map[string][]*Resource {
	m := make(map[string][]*Resource)
	for i := range s.Resources {
		cat := s.Resources[i].Category
		m[cat] = append(m[cat], &s.Resources[i])
	}
	return m
}

// Categories returns sorted unique category names.
func (s *Schema) Categories() []string {
	seen := make(map[string]bool)
	for _, r := range s.Resources {
		seen[r.Category] = true
	}
	cats := make([]string, 0, len(seen))
	for c := range seen {
		cats = append(cats, c)
	}
	sort.Strings(cats)
	return cats
}

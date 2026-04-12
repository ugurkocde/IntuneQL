package schema

import (
	"testing"
)

func TestLoadSchema_ParsesWithoutError(t *testing.T) {
	s, err := LoadSchema()
	if err != nil {
		t.Fatalf("LoadSchema() error: %v", err)
	}
	if s == nil {
		t.Fatal("LoadSchema() returned nil")
	}
}

func TestLoadSchema_ResourceCountGreaterThanZero(t *testing.T) {
	s, err := LoadSchema()
	if err != nil {
		t.Fatalf("LoadSchema() error: %v", err)
	}
	if len(s.Resources) == 0 {
		t.Error("LoadSchema() returned 0 resources")
	}
	t.Logf("schema contains %d resources", len(s.Resources))
}

func TestLoadSchema_ResourcesHaveRequiredFields(t *testing.T) {
	s, err := LoadSchema()
	if err != nil {
		t.Fatalf("LoadSchema() error: %v", err)
	}

	for _, r := range s.Resources {
		if r.ID == "" {
			t.Errorf("resource with empty ID found: %+v", r)
		}
		if r.DisplayName == "" {
			t.Errorf("resource %q has empty DisplayName", r.ID)
		}
		if r.Endpoint == "" {
			t.Errorf("resource %q has empty Endpoint", r.ID)
		}
		if r.Category == "" {
			t.Errorf("resource %q has empty Category", r.ID)
		}
	}
}

func TestFindResource_ManagedDevices(t *testing.T) {
	s, err := LoadSchema()
	if err != nil {
		t.Fatalf("LoadSchema() error: %v", err)
	}

	r := s.FindResource("managedDevices")
	if r == nil {
		t.Fatal("FindResource(\"managedDevices\") returned nil")
	}
	if r.ID != "managedDevices" {
		t.Errorf("FindResource returned resource with ID %q, want %q", r.ID, "managedDevices")
	}
	if r.DisplayName == "" {
		t.Error("managedDevices resource has empty DisplayName")
	}
	if len(r.Properties) == 0 {
		t.Error("managedDevices resource has 0 properties")
	}
}

func TestFindResource_Nonexistent(t *testing.T) {
	s, err := LoadSchema()
	if err != nil {
		t.Fatalf("LoadSchema() error: %v", err)
	}

	r := s.FindResource("nonexistent_resource_xyzzy_12345")
	if r != nil {
		t.Errorf("FindResource(\"nonexistent\") should return nil, got %+v", r)
	}
}

func TestCategories(t *testing.T) {
	s, err := LoadSchema()
	if err != nil {
		t.Fatalf("LoadSchema() error: %v", err)
	}

	cats := s.Categories()
	if len(cats) == 0 {
		t.Error("Categories() returned 0 categories")
	}

	// Verify sorted
	for i := 1; i < len(cats); i++ {
		if cats[i-1] > cats[i] {
			t.Errorf("categories not sorted: %q > %q", cats[i-1], cats[i])
			break
		}
	}

	t.Logf("schema has %d categories", len(cats))
}

func TestResourcesByCategory(t *testing.T) {
	s, err := LoadSchema()
	if err != nil {
		t.Fatalf("LoadSchema() error: %v", err)
	}

	byCategory := s.ResourcesByCategory()
	if len(byCategory) == 0 {
		t.Error("ResourcesByCategory() returned empty map")
	}

	// Every resource should appear in its category
	totalInCategories := 0
	for _, resources := range byCategory {
		totalInCategories += len(resources)
	}
	if totalInCategories != len(s.Resources) {
		t.Errorf("ResourcesByCategory total = %d, want %d", totalInCategories, len(s.Resources))
	}
}

func TestFindResource_HasProperties(t *testing.T) {
	s, err := LoadSchema()
	if err != nil {
		t.Fatalf("LoadSchema() error: %v", err)
	}

	// Find a resource with properties
	var found *Resource
	for i := range s.Resources {
		if len(s.Resources[i].Properties) > 0 {
			found = &s.Resources[i]
			break
		}
	}
	if found == nil {
		t.Fatal("no resource with properties found")
	}

	// Verify properties have names and types
	for _, p := range found.Properties {
		if p.Name == "" {
			t.Errorf("resource %q has property with empty name", found.ID)
		}
		if p.Type == "" {
			t.Errorf("resource %q property %q has empty type", found.ID, p.Name)
		}
	}
}

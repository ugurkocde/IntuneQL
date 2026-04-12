package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ugurkocde/IntuneQL/internal/schema"
)

// queryInput matches the structure of a community query submission.
type queryInput struct {
	Resource      string      `json:"resource"`
	SelectedProps []string    `json:"selectedProps"`
	Filters       []filterRow `json:"filters"`
	Top           int         `json:"top"`
	Skip          int         `json:"skip"`
	APIVersion    string      `json:"apiVersion"`
	ReportAction  string      `json:"reportAction,omitempty"`
}

type filterRow struct {
	Property string      `json:"property"`
	Operator string      `json:"operator"`
	Value    filterValue `json:"value"`
}

type filterValue struct {
	Raw          string `json:"raw,omitempty"`
	IsRelative   bool   `json:"isRelative,omitempty"`
	RelativeN    int    `json:"relativeN,omitempty"`
	RelativeUnit string `json:"relativeUnit,omitempty"`
}

var validOperators = map[string]bool{
	"eq":         true,
	"ne":         true,
	"gt":         true,
	"lt":         true,
	"ge":         true,
	"le":         true,
	"startsWith": true,
	"contains":   true,
}

var validAPIVersions = map[string]bool{
	"beta": true,
	"v1.0": true,
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to read stdin: %v\n", err)
		os.Exit(1)
	}

	input := strings.TrimSpace(string(data))
	if input == "" {
		fmt.Fprintf(os.Stderr, "error: no input provided on stdin\n")
		os.Exit(1)
	}

	var q queryInput
	if err := json.Unmarshal([]byte(input), &q); err != nil {
		fmt.Fprintf(os.Stderr, "error: invalid JSON: %v\n", err)
		os.Exit(1)
	}

	s, err := schema.LoadSchema()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to load schema: %v\n", err)
		os.Exit(1)
	}

	errors := validate(q, s)
	if len(errors) > 0 {
		fmt.Fprintf(os.Stderr, "validation failed with %d error(s):\n", len(errors))
		for _, e := range errors {
			fmt.Fprintf(os.Stderr, "  - %s\n", e)
		}
		os.Exit(1)
	}

	fmt.Println("validation passed")
}

func validate(q queryInput, s *schema.Schema) []string {
	var errs []string

	// Validate resource exists
	if q.Resource == "" {
		errs = append(errs, "resource is required")
		return errs
	}

	res := s.FindResource(q.Resource)
	if res == nil {
		errs = append(errs, fmt.Sprintf("resource %q not found in schema", q.Resource))
		return errs
	}

	// Build property lookup maps
	propMap := make(map[string]*schema.Property)
	for i := range res.Properties {
		propMap[res.Properties[i].Name] = &res.Properties[i]
	}

	// Validate selectedProps
	for _, propName := range q.SelectedProps {
		prop, ok := propMap[propName]
		if !ok {
			errs = append(errs, fmt.Sprintf("selectedProps: property %q does not exist on resource %q", propName, q.Resource))
			continue
		}
		if !prop.Selectable {
			errs = append(errs, fmt.Sprintf("selectedProps: property %q on resource %q is not selectable", propName, q.Resource))
		}
	}

	// Validate filters
	for i, f := range q.Filters {
		if f.Property == "" {
			errs = append(errs, fmt.Sprintf("filters[%d]: property is required", i))
			continue
		}

		prop, ok := propMap[f.Property]
		if !ok {
			errs = append(errs, fmt.Sprintf("filters[%d]: property %q does not exist on resource %q", i, f.Property, q.Resource))
			continue
		}

		if !prop.Filterable {
			errs = append(errs, fmt.Sprintf("filters[%d]: property %q on resource %q is not filterable", i, f.Property, q.Resource))
		}

		if !validOperators[f.Operator] {
			errs = append(errs, fmt.Sprintf("filters[%d]: invalid operator %q (valid: eq, ne, gt, lt, ge, le, startsWith, contains)", i, f.Operator))
		}

		// Validate enum values if the property has enumValues defined
		if len(prop.EnumValues) > 0 && f.Value.Raw != "" {
			rawVal := strings.Trim(f.Value.Raw, "'\"")
			found := false
			for _, ev := range prop.EnumValues {
				if ev == rawVal {
					found = true
					break
				}
			}
			if !found {
				errs = append(errs, fmt.Sprintf("filters[%d]: value %q is not a valid enum value for property %q (valid: %s)", i, rawVal, f.Property, strings.Join(prop.EnumValues, ", ")))
			}
		}
	}

	// Validate top
	if q.Top < 0 || q.Top > 999 {
		errs = append(errs, fmt.Sprintf("top must be between 1 and 999, got %d", q.Top))
	}

	// Validate apiVersion
	if q.APIVersion != "" && !validAPIVersions[q.APIVersion] {
		errs = append(errs, fmt.Sprintf("apiVersion must be \"beta\" or \"v1.0\", got %q", q.APIVersion))
	}

	return errs
}

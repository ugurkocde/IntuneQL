package ai

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ugurkocde/IntuneQL/internal/query"
	"github.com/ugurkocde/IntuneQL/internal/schema"
)

// BuildSystemPrompt constructs a schema-aware system prompt for the LLM.
// It injects a condensed version of the schema listing all resources,
// their filterable properties, types, and enum values. The condensed
// format is designed to fit within ~3K tokens.
func BuildSystemPrompt(s *schema.Schema) string {
	var b strings.Builder

	b.WriteString(`You are an Intune Graph API query builder. Given a natural language request from
an Intune administrator, return ONLY a valid JSON object matching the query state
schema below. No explanation, no markdown, no code fences -- just the JSON.

Query state schema:
{
  "resource": "string -- one of the available resources listed below",
  "selectedProps": ["array of property names to select"],
  "filters": [
    {
      "property": "property name",
      "operator": "one of: eq, ne, gt, lt, ge, le, startsWith, contains",
      "value": {
        "raw": "the filter value as a string (wrap strings in single quotes)",
        "isRelative": false
      }
    }
  ],
  "top": 999,
  "skip": 0,
  "apiVersion": "beta or v1.0"
}

For date-relative filters (e.g. "last 30 days", "past week"), use:
{
  "property": "dateProperty",
  "operator": "ge or le",
  "value": { "isRelative": true, "relativeN": 30, "relativeUnit": "d" }
}
Units: "d" = days, "h" = hours, "w" = weeks.

Available resources and their properties:

`)

	for _, r := range s.Resources {
		b.WriteString(fmt.Sprintf("%s (%s, %s)\n", r.ID, r.Category, r.ApiVersion))
		b.WriteString("  Props: ")

		var props []string
		for _, p := range r.Properties {
			desc := p.Name
			if p.Filterable {
				desc += "*"
			}
			switch {
			case p.Type == "Enum" && len(p.EnumValues) > 0:
				desc += fmt.Sprintf("(enum: %s)", strings.Join(p.EnumValues, "|"))
			case p.Type == "DateTimeOffset":
				desc += "(date"
				if p.RelativeDate {
					desc += ",rel"
				}
				desc += ")"
			case p.Type == "Boolean":
				desc += "(bool)"
			case p.Type == "Int32" || p.Type == "Int64":
				desc += "(int)"
			}
			props = append(props, desc)
		}
		b.WriteString(strings.Join(props, ", "))
		b.WriteString("\n  * = filterable\n\n")
	}

	return b.String()
}

// BuildUserPrompt wraps the admin's natural language input with
// formatting instructions for the LLM.
func BuildUserPrompt(naturalLanguage string) string {
	return fmt.Sprintf(
		"Generate an Intune Graph API query for: %s\n\nReturn ONLY the JSON object, no explanation.",
		naturalLanguage,
	)
}

// ParseQueryState extracts and validates a query.State from the LLM response.
// It strips markdown code fences if present, unmarshals JSON, and performs
// basic validation against the schema.
func ParseQueryState(response string, s *schema.Schema) (*query.State, error) {
	cleaned := stripCodeFences(response)
	cleaned = strings.TrimSpace(cleaned)

	var state query.State
	if err := json.Unmarshal([]byte(cleaned), &state); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	// Validate resource exists
	if state.Resource == "" {
		return nil, fmt.Errorf("missing resource field")
	}
	resource := s.FindResource(state.Resource)
	if resource == nil {
		return nil, fmt.Errorf("resource %q does not exist in schema", state.Resource)
	}

	// Build lookup maps for validation
	selectableProps := make(map[string]bool)
	filterableProps := make(map[string]bool)
	propTypes := make(map[string]*schema.Property)
	for i := range resource.Properties {
		p := &resource.Properties[i]
		if p.Selectable {
			selectableProps[p.Name] = true
		}
		if p.Filterable {
			filterableProps[p.Name] = true
		}
		propTypes[p.Name] = p
	}

	// Validate selected properties
	var errors []string
	for _, prop := range state.SelectedProps {
		if !selectableProps[prop] {
			errors = append(errors, fmt.Sprintf("property %q is not selectable on %s", prop, state.Resource))
		}
	}

	// Validate filter rows
	validOps := map[string]bool{
		"eq": true, "ne": true, "gt": true, "lt": true,
		"ge": true, "le": true, "startsWith": true, "contains": true,
	}
	for _, f := range state.Filters {
		if !filterableProps[f.Property] {
			errors = append(errors, fmt.Sprintf("property %q is not filterable on %s", f.Property, state.Resource))
		}
		if !validOps[string(f.Operator)] {
			errors = append(errors, fmt.Sprintf("operator %q is invalid, use one of: eq, ne, gt, lt, ge, le, startsWith, contains", f.Operator))
		}
		// Validate enum values
		if p, ok := propTypes[f.Property]; ok && p.Type == "Enum" && len(p.EnumValues) > 0 && !f.Value.IsRelative {
			val := strings.Trim(f.Value.Raw, "'")
			found := false
			for _, ev := range p.EnumValues {
				if ev == val {
					found = true
					break
				}
			}
			if !found {
				errors = append(errors, fmt.Sprintf("value %q is not a valid enum value for %s (valid: %s)",
					val, f.Property, strings.Join(p.EnumValues, ", ")))
			}
		}
	}

	// Validate API version
	if state.APIVersion != "" && state.APIVersion != "beta" && state.APIVersion != "v1.0" {
		errors = append(errors, fmt.Sprintf("apiVersion %q is invalid, use \"beta\" or \"v1.0\"", state.APIVersion))
	}

	if len(errors) > 0 {
		return nil, fmt.Errorf("validation errors:\n- %s", strings.Join(errors, "\n- "))
	}

	// Apply defaults
	if state.APIVersion == "" {
		state.APIVersion = resource.ApiVersion
	}
	if state.Top == 0 {
		state.Top = 25
	}

	// Mark all filters as active
	for i := range state.Filters {
		state.Filters[i].Active = true
	}

	return &state, nil
}

// BuildRetryPrompt creates a follow-up prompt that includes the original
// query and validation errors, asking the LLM to fix and resubmit.
func BuildRetryPrompt(originalQuery string, validationError string) string {
	return fmt.Sprintf(`Your previous response had errors:
%s

Original query: %s

Fix these errors and return the corrected JSON only.`, validationError, originalQuery)
}

// stripCodeFences removes markdown code fences from the response.
// Handles ```json ... ``` and ``` ... ``` patterns.
func stripCodeFences(s string) string {
	s = strings.TrimSpace(s)

	// Remove opening code fence
	if strings.HasPrefix(s, "```json") {
		s = strings.TrimPrefix(s, "```json")
	} else if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```")
	}

	// Remove closing code fence
	if strings.HasSuffix(s, "```") {
		s = strings.TrimSuffix(s, "```")
	}

	return strings.TrimSpace(s)
}

package query

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// FilterOperator represents OData filter comparison operators.
type FilterOperator string

const (
	OpEq         FilterOperator = "eq"
	OpNe         FilterOperator = "ne"
	OpGt         FilterOperator = "gt"
	OpLt         FilterOperator = "lt"
	OpGe         FilterOperator = "ge"
	OpLe         FilterOperator = "le"
	OpStartsWith FilterOperator = "startsWith"
	OpContains   FilterOperator = "contains"
)

// RelativeDateUnit represents time units for relative date shortcuts.
type RelativeDateUnit string

const (
	UnitDays  RelativeDateUnit = "d"
	UnitHours RelativeDateUnit = "h"
	UnitWeeks RelativeDateUnit = "w"
)

// FilterValue holds either a raw string value or a relative date expression.
type FilterValue struct {
	Raw          string           `json:"raw,omitempty"`
	IsRelative   bool             `json:"isRelative,omitempty"`
	RelativeN    int              `json:"relativeN,omitempty"`
	RelativeUnit RelativeDateUnit `json:"relativeUnit,omitempty"`
}

// nowFunc is the time source used for relative date resolution.
// Tests can replace this with a fixed-time function.
var nowFunc = time.Now

// ToGraphString resolves the filter value for use in a Graph API $filter clause.
// Relative dates are resolved to ISO 8601 timestamps relative to time.Now().
func (fv FilterValue) ToGraphString() string {
	if !fv.IsRelative {
		return fv.Raw
	}

	now := nowFunc().UTC()
	var resolved time.Time
	switch fv.RelativeUnit {
	case UnitDays:
		resolved = now.AddDate(0, 0, -fv.RelativeN)
	case UnitHours:
		resolved = now.Add(-time.Duration(fv.RelativeN) * time.Hour)
	case UnitWeeks:
		resolved = now.AddDate(0, 0, -fv.RelativeN*7)
	default:
		resolved = now.AddDate(0, 0, -fv.RelativeN)
	}
	return resolved.Format(time.RFC3339)
}

// ToDisplayString returns a human-readable representation for the TUI.
func (fv FilterValue) ToDisplayString() string {
	if !fv.IsRelative {
		return fv.Raw
	}

	var unit string
	switch fv.RelativeUnit {
	case UnitDays:
		unit = "day"
	case UnitHours:
		unit = "hour"
	case UnitWeeks:
		unit = "week"
	default:
		unit = "unit"
	}
	if fv.RelativeN != 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s ago", fv.RelativeN, unit)
}

// FilterRow represents a single filter condition in a query.
type FilterRow struct {
	Property string         `json:"property"`
	Operator FilterOperator `json:"operator"`
	Value    FilterValue    `json:"value"`
	Active   bool           `json:"active,omitempty"`
}

// State captures the full state of a query being built.
type State struct {
	Resource      string      `json:"resource"`
	Endpoint      string      `json:"endpoint,omitempty"` // populated from schema.Resource.Endpoint
	SelectedProps []string    `json:"selectedProps"`
	Filters       []FilterRow `json:"filters"`
	Top           int         `json:"top"`
	Skip          int         `json:"skip"`
	APIVersion    string      `json:"apiVersion"`
	ReportAction  string      `json:"reportAction,omitempty"`
}

// IsPostReport returns true if the query uses a POST-based report action.
func (s *State) IsPostReport() bool {
	return s.ReportAction != ""
}

// DefaultState returns a new State with default values.
func DefaultState() State {
	return State{
		Top:        25,
		APIVersion: "beta",
	}
}

// graphBaseURL returns the base URL for the Microsoft Graph API.
func graphBaseURL(apiVersion string) string {
	return "https://graph.microsoft.com/" + apiVersion
}

// BuildSelect returns the OData $select clause from selected properties.
func (s *State) BuildSelect() string {
	if len(s.SelectedProps) == 0 {
		return ""
	}
	return strings.Join(s.SelectedProps, ",")
}

// quoteODataString wraps a value in OData single-quotes, escaping embedded
// single quotes per the OData standard (' -> '').
func quoteODataString(val string) string {
	if len(val) >= 2 && val[0] == '\'' && val[len(val)-1] == '\'' {
		return val
	}
	escaped := strings.ReplaceAll(val, "'", "''")
	return "'" + escaped + "'"
}

// isNonStringLiteral returns true if val looks like a number, boolean, or null
// and should not be single-quoted in OData.
func isNonStringLiteral(val string) bool {
	lower := strings.ToLower(val)
	if lower == "true" || lower == "false" || lower == "null" {
		return true
	}
	if len(val) == 0 {
		return false
	}
	dotSeen := false
	for i, c := range val {
		if c == '-' && i == 0 {
			continue
		}
		if c == '.' && !dotSeen {
			dotSeen = true
			continue
		}
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// BuildFilter builds the OData $filter clause from active filter rows.
func (s *State) BuildFilter() string {
	var parts []string
	for _, f := range s.Filters {
		if !f.Active || f.Property == "" {
			continue
		}
		val := f.Value.ToGraphString()
		switch f.Operator {
		case OpStartsWith:
			if !isNonStringLiteral(val) && !f.Value.IsRelative {
				val = quoteODataString(val)
			}
			parts = append(parts, fmt.Sprintf("startsWith(%s,%s)", f.Property, val))
		case OpContains:
			if !isNonStringLiteral(val) && !f.Value.IsRelative {
				val = quoteODataString(val)
			}
			parts = append(parts, fmt.Sprintf("contains(%s,%s)", f.Property, val))
		default:
			if !isNonStringLiteral(val) && !f.Value.IsRelative {
				val = quoteODataString(val)
			}
			parts = append(parts, fmt.Sprintf("%s %s %s", f.Property, string(f.Operator), val))
		}
	}
	return strings.Join(parts, " and ")
}

// BuildBaseURL returns just the Graph API base URL without any query parameters.
// Used for singleton resources that don't support OData query options.
func (s *State) BuildBaseURL() string {
	if s.Resource == "" {
		return ""
	}
	endpoint := s.Endpoint
	if endpoint == "" {
		endpoint = "/deviceManagement/" + s.Resource
	}
	return graphBaseURL(s.APIVersion) + endpoint
}

// BuildURL builds the full Graph API GET URL with $select, $filter, $top, $skip.
func (s *State) BuildURL() string {
	if s.Resource == "" {
		return ""
	}

	endpoint := s.Endpoint
	if endpoint == "" {
		endpoint = "/deviceManagement/" + s.Resource
	}

	base := graphBaseURL(s.APIVersion) + endpoint

	params := url.Values{}
	if sel := s.BuildSelect(); sel != "" {
		params.Set("$select", sel)
	}
	if filter := s.BuildFilter(); filter != "" {
		params.Set("$filter", filter)
	}
	if s.Top > 0 {
		params.Set("$top", fmt.Sprintf("%d", s.Top))
	}
	if s.Skip > 0 {
		params.Set("$skip", fmt.Sprintf("%d", s.Skip))
	}

	if len(params) == 0 {
		return base
	}
	return base + "?" + params.Encode()
}

// BuildPostBody builds a POST JSON body for report resources.
func (s *State) BuildPostBody() string {
	body := map[string]interface{}{}

	if s.ReportAction != "" {
		body["reportName"] = s.ReportAction
	}

	if sel := s.BuildSelect(); sel != "" {
		body["select"] = s.SelectedProps
	}
	if filter := s.BuildFilter(); filter != "" {
		body["filter"] = filter
	}
	if s.Top > 0 {
		body["top"] = s.Top
	}
	if s.Skip > 0 {
		body["skip"] = s.Skip
	}

	data, err := json.MarshalIndent(body, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(data)
}

package ai

import (
	"strings"
	"testing"

	"github.com/ugurkocde/IntuneQL/internal/query"
	"github.com/ugurkocde/IntuneQL/internal/schema"
)

func testSchema() *schema.Schema {
	return &schema.Schema{
		Version: "1.0",
		Resources: []schema.Resource{
			{
				ID:          "managedDevices",
				DisplayName: "Managed Devices",
				Endpoint:    "/deviceManagement/managedDevices",
				Category:    "devices",
				ApiVersion:  "beta",
				Properties: []schema.Property{
					{Name: "deviceName", Type: "String", Filterable: true, Selectable: true},
					{Name: "osVersion", Type: "String", Filterable: true, Selectable: true},
					{Name: "complianceState", Type: "Enum", Filterable: true, Selectable: true, EnumValues: []string{"compliant", "noncompliant", "unknown"}},
					{Name: "lastSyncDateTime", Type: "DateTimeOffset", Filterable: true, Selectable: true, RelativeDate: true},
					{Name: "id", Type: "String", Filterable: false, Selectable: true},
					{Name: "managedDeviceOwnerType", Type: "String", Filterable: false, Selectable: false},
				},
			},
			{
				ID:          "mobileApps",
				DisplayName: "Mobile Apps",
				Endpoint:    "/deviceAppManagement/mobileApps",
				Category:    "apps",
				ApiVersion:  "v1.0",
				Properties: []schema.Property{
					{Name: "displayName", Type: "String", Filterable: true, Selectable: true},
					{Name: "id", Type: "String", Filterable: false, Selectable: true},
				},
			},
		},
	}
}

func TestBuildSystemPrompt(t *testing.T) {
	s := testSchema()
	prompt := BuildSystemPrompt(s)

	checks := []struct {
		name     string
		contains string
	}{
		{"intro text", "You are an Intune Graph API query builder"},
		{"managedDevices resource", "managedDevices"},
		{"mobileApps resource", "mobileApps"},
		{"enum annotation", "(enum: compliant|noncompliant|unknown)"},
		{"relative date annotation", "(date,rel)"},
		{"filterable legend", "* = filterable"},
	}
	for _, tc := range checks {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(prompt, tc.contains) {
				t.Errorf("BuildSystemPrompt output missing %q", tc.contains)
			}
		})
	}
}

func TestBuildUserPrompt(t *testing.T) {
	input := "show me all noncompliant Windows devices"
	prompt := BuildUserPrompt(input)

	if !strings.Contains(prompt, input) {
		t.Errorf("BuildUserPrompt missing natural language input verbatim")
	}
	if !strings.Contains(prompt, "Return ONLY the JSON object") {
		t.Errorf("BuildUserPrompt missing JSON-only instruction")
	}
}

func TestParseQueryState(t *testing.T) {
	s := testSchema()

	tests := []struct {
		name     string
		response string
		wantErr  string // substring expected in error; empty means no error
		validate func(t *testing.T, st *query.State)
	}{
		{
			name: "valid JSON with known resource",
			response: `{
				"resource": "managedDevices",
				"selectedProps": ["deviceName", "osVersion"],
				"filters": [
					{"property": "complianceState", "operator": "eq", "value": {"raw": "'noncompliant'"}}
				],
				"top": 50,
				"apiVersion": "beta"
			}`,
			validate: func(t *testing.T, st *query.State) {
				if st.Resource != "managedDevices" {
					t.Errorf("Resource = %q, want %q", st.Resource, "managedDevices")
				}
				if len(st.SelectedProps) != 2 {
					t.Errorf("SelectedProps len = %d, want 2", len(st.SelectedProps))
				}
				if st.Top != 50 {
					t.Errorf("Top = %d, want 50", st.Top)
				}
				if st.APIVersion != "beta" {
					t.Errorf("APIVersion = %q, want %q", st.APIVersion, "beta")
				}
			},
		},
		{
			name: "defaults applied: apiVersion from resource and top=25",
			response: `{
				"resource": "mobileApps",
				"selectedProps": ["displayName"],
				"filters": []
			}`,
			validate: func(t *testing.T, st *query.State) {
				if st.APIVersion != "v1.0" {
					t.Errorf("APIVersion = %q, want %q (from resource)", st.APIVersion, "v1.0")
				}
				if st.Top != 25 {
					t.Errorf("Top = %d, want 25 (default)", st.Top)
				}
			},
		},
		{
			name: "all filter Active fields set to true",
			response: `{
				"resource": "managedDevices",
				"selectedProps": ["deviceName"],
				"filters": [
					{"property": "deviceName", "operator": "startsWith", "value": {"raw": "'Win'"}},
					{"property": "osVersion", "operator": "contains", "value": {"raw": "'10'"}}
				],
				"top": 10,
				"apiVersion": "beta"
			}`,
			validate: func(t *testing.T, st *query.State) {
				for i, f := range st.Filters {
					if !f.Active {
						t.Errorf("Filters[%d].Active = false, want true", i)
					}
				}
			},
		},
		{
			name:     "error: empty resource field",
			response: `{"resource": "", "selectedProps": [], "filters": []}`,
			wantErr:  "missing resource",
		},
		{
			name:     "error: unknown resource",
			response: `{"resource": "unknownThing", "selectedProps": [], "filters": []}`,
			wantErr:  "does not exist",
		},
		{
			name: "error: non-selectable property in selectedProps",
			response: `{
				"resource": "managedDevices",
				"selectedProps": ["managedDeviceOwnerType"],
				"filters": []
			}`,
			wantErr: "not selectable",
		},
		{
			name: "error: non-filterable property in filter",
			response: `{
				"resource": "managedDevices",
				"selectedProps": [],
				"filters": [{"property": "id", "operator": "eq", "value": {"raw": "'abc'"}}]
			}`,
			wantErr: "not filterable",
		},
		{
			name: "error: invalid operator",
			response: `{
				"resource": "managedDevices",
				"selectedProps": [],
				"filters": [{"property": "deviceName", "operator": "like", "value": {"raw": "'test'"}}]
			}`,
			wantErr: "invalid",
		},
		{
			name: "error: invalid enum value",
			response: `{
				"resource": "managedDevices",
				"selectedProps": [],
				"filters": [{"property": "complianceState", "operator": "eq", "value": {"raw": "'badvalue'"}}]
			}`,
			wantErr: "not a valid enum value",
		},
		{
			name: "error: invalid apiVersion",
			response: `{
				"resource": "managedDevices",
				"selectedProps": [],
				"filters": [],
				"apiVersion": "v2.0"
			}`,
			wantErr: "invalid",
		},
		{
			name:     "error: malformed JSON",
			response: `{not json at all`,
			wantErr:  "invalid JSON",
		},
		{
			name:     "code fence stripping: json tag",
			response: "```json\n{\"resource\": \"mobileApps\", \"selectedProps\": [\"displayName\"], \"filters\": []}\n```",
			validate: func(t *testing.T, st *query.State) {
				if st.Resource != "mobileApps" {
					t.Errorf("Resource = %q, want %q after code fence stripping", st.Resource, "mobileApps")
				}
			},
		},
		{
			name:     "code fence stripping: no lang tag",
			response: "```\n{\"resource\": \"mobileApps\", \"selectedProps\": [\"displayName\"], \"filters\": []}\n```",
			validate: func(t *testing.T, st *query.State) {
				if st.Resource != "mobileApps" {
					t.Errorf("Resource = %q, want %q after code fence stripping", st.Resource, "mobileApps")
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			state, err := ParseQueryState(tc.response, s)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Errorf("error = %q, want substring %q", err.Error(), tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.validate != nil {
				tc.validate(t, state)
			}
		})
	}
}

func TestBuildRetryPrompt(t *testing.T) {
	original := "show noncompliant devices"
	validationErr := "property \"badProp\" is not selectable"
	prompt := BuildRetryPrompt(original, validationErr)

	if !strings.Contains(prompt, original) {
		t.Errorf("BuildRetryPrompt missing original query text")
	}
	if !strings.Contains(prompt, validationErr) {
		t.Errorf("BuildRetryPrompt missing validation error text")
	}
	if !strings.Contains(prompt, "Fix these errors") {
		t.Errorf("BuildRetryPrompt missing 'Fix these errors' instruction")
	}
}

func TestStripCodeFences(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "plain JSON unchanged",
			input: `{"resource": "managedDevices"}`,
			want:  `{"resource": "managedDevices"}`,
		},
		{
			name:  "json code fence stripped",
			input: "```json\n{\"resource\": \"managedDevices\"}\n```",
			want:  `{"resource": "managedDevices"}`,
		},
		{
			name:  "plain code fence stripped",
			input: "```\n{\"resource\": \"managedDevices\"}\n```",
			want:  `{"resource": "managedDevices"}`,
		},
		{
			name:  "leading and trailing whitespace trimmed",
			input: "  \n  {\"resource\": \"managedDevices\"}  \n  ",
			want:  `{"resource": "managedDevices"}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := stripCodeFences(tc.input)
			if got != tc.want {
				t.Errorf("stripCodeFences(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

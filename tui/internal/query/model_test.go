package query

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestDefaultState(t *testing.T) {
	s := DefaultState()
	if s.Top != 25 {
		t.Errorf("DefaultState().Top = %d, want 25", s.Top)
	}
	if s.APIVersion != "beta" {
		t.Errorf("DefaultState().APIVersion = %q, want %q", s.APIVersion, "beta")
	}
	if s.Resource != "" {
		t.Errorf("DefaultState().Resource = %q, want empty", s.Resource)
	}
	if len(s.SelectedProps) != 0 {
		t.Errorf("DefaultState().SelectedProps len = %d, want 0", len(s.SelectedProps))
	}
	if len(s.Filters) != 0 {
		t.Errorf("DefaultState().Filters len = %d, want 0", len(s.Filters))
	}
	if s.Skip != 0 {
		t.Errorf("DefaultState().Skip = %d, want 0", s.Skip)
	}
	if s.ReportAction != "" {
		t.Errorf("DefaultState().ReportAction = %q, want empty", s.ReportAction)
	}
}

func TestBuildURL_EmptyState(t *testing.T) {
	s := DefaultState()
	got := s.BuildURL()
	if got != "" {
		t.Errorf("BuildURL() with empty resource = %q, want empty", got)
	}
}

func TestBuildURL_WithResource(t *testing.T) {
	s := DefaultState()
	s.Resource = "managedDevices"
	got := s.BuildURL()
	if !strings.HasPrefix(got, "https://graph.microsoft.com/beta/deviceManagement/managedDevices") {
		t.Errorf("BuildURL() = %q, want prefix with managedDevices endpoint", got)
	}
	if !strings.Contains(got, "top=25") {
		t.Errorf("BuildURL() = %q, should contain top=25", got)
	}
}

func TestBuildURL_WithEndpoint(t *testing.T) {
	s := DefaultState()
	s.Resource = "managedDevices"
	s.Endpoint = "/deviceManagement/managedDevices"
	got := s.BuildURL()
	if !strings.Contains(got, "/deviceManagement/managedDevices") {
		t.Errorf("BuildURL() = %q, should contain explicit endpoint", got)
	}
}

func TestBuildURL_WithSelect(t *testing.T) {
	s := DefaultState()
	s.Resource = "managedDevices"
	s.SelectedProps = []string{"deviceName", "osVersion"}
	got := s.BuildURL()
	if !strings.Contains(got, "%24select=deviceName%2CosVersion") {
		t.Errorf("BuildURL() = %q, should contain $select=deviceName,osVersion (encoded)", got)
	}
}

func TestBuildURL_WithFilter(t *testing.T) {
	s := DefaultState()
	s.Resource = "managedDevices"
	s.Filters = []FilterRow{
		{Property: "deviceName", Operator: OpEq, Value: FilterValue{Raw: "TestDevice"}, Active: true},
	}
	got := s.BuildURL()
	if !strings.Contains(got, "%24filter=") {
		t.Errorf("BuildURL() = %q, should contain $filter", got)
	}
}

func TestBuildURL_WithTopSkip(t *testing.T) {
	s := DefaultState()
	s.Resource = "managedDevices"
	s.Top = 50
	s.Skip = 10
	got := s.BuildURL()
	if !strings.Contains(got, "top=50") {
		t.Errorf("BuildURL() = %q, should contain top=50", got)
	}
	if !strings.Contains(got, "skip=10") {
		t.Errorf("BuildURL() = %q, should contain skip=10", got)
	}
}

func TestBuildURL_FullCombination(t *testing.T) {
	s := State{
		Resource:      "managedDevices",
		Endpoint:      "/deviceManagement/managedDevices",
		SelectedProps: []string{"deviceName", "osVersion"},
		Filters: []FilterRow{
			{Property: "deviceName", Operator: OpStartsWith, Value: FilterValue{Raw: "WIN"}, Active: true},
		},
		Top:        10,
		Skip:       5,
		APIVersion: "beta",
	}
	got := s.BuildURL()
	if !strings.HasPrefix(got, "https://graph.microsoft.com/beta/deviceManagement/managedDevices?") {
		t.Errorf("BuildURL() = %q, bad prefix", got)
	}
	for _, param := range []string{"select=", "filter=", "top=10", "skip=5"} {
		if !strings.Contains(got, param) {
			t.Errorf("BuildURL() = %q, missing param %q", got, param)
		}
	}
}

func TestBuildSelect_Empty(t *testing.T) {
	s := DefaultState()
	if got := s.BuildSelect(); got != "" {
		t.Errorf("BuildSelect() = %q, want empty", got)
	}
}

func TestBuildSelect_Single(t *testing.T) {
	s := DefaultState()
	s.SelectedProps = []string{"deviceName"}
	if got := s.BuildSelect(); got != "deviceName" {
		t.Errorf("BuildSelect() = %q, want %q", got, "deviceName")
	}
}

func TestBuildSelect_Multiple(t *testing.T) {
	s := DefaultState()
	s.SelectedProps = []string{"deviceName", "osVersion", "complianceState"}
	got := s.BuildSelect()
	want := "deviceName,osVersion,complianceState"
	if got != want {
		t.Errorf("BuildSelect() = %q, want %q", got, want)
	}
}

func TestBuildFilter_AllOperators(t *testing.T) {
	tests := []struct {
		name     string
		operator FilterOperator
		property string
		value    string
		want     string
	}{
		{"eq", OpEq, "deviceName", "TestDevice", "deviceName eq 'TestDevice'"},
		{"ne", OpNe, "osVersion", "10.0", "osVersion ne 10.0"},
		{"gt_number", OpGt, "totalStorage", "100", "totalStorage gt 100"},
		{"lt_number", OpLt, "totalStorage", "50", "totalStorage lt 50"},
		{"ge_number", OpGe, "totalStorage", "200", "totalStorage ge 200"},
		{"le_number", OpLe, "totalStorage", "300", "totalStorage le 300"},
		{"startsWith", OpStartsWith, "deviceName", "WIN", "startsWith(deviceName,'WIN')"},
		{"contains", OpContains, "deviceName", "laptop", "contains(deviceName,'laptop')"},
		{"eq_bool", OpEq, "isEncrypted", "true", "isEncrypted eq true"},
		{"eq_null", OpEq, "lastSyncDateTime", "null", "lastSyncDateTime eq null"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := DefaultState()
			s.Filters = []FilterRow{
				{Property: tt.property, Operator: tt.operator, Value: FilterValue{Raw: tt.value}, Active: true},
			}
			got := s.BuildFilter()
			if got != tt.want {
				t.Errorf("BuildFilter() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildFilter_ODataQuoting(t *testing.T) {
	s := DefaultState()
	s.Filters = []FilterRow{
		{Property: "deviceName", Operator: OpEq, Value: FilterValue{Raw: "O'Brien's Device"}, Active: true},
	}
	got := s.BuildFilter()
	want := "deviceName eq 'O''Brien''s Device'"
	if got != want {
		t.Errorf("BuildFilter() = %q, want %q", got, want)
	}
}

func TestBuildFilter_PreQuotedValue(t *testing.T) {
	s := DefaultState()
	s.Filters = []FilterRow{
		{Property: "deviceName", Operator: OpEq, Value: FilterValue{Raw: "'already-quoted'"}, Active: true},
	}
	got := s.BuildFilter()
	want := "deviceName eq 'already-quoted'"
	if got != want {
		t.Errorf("BuildFilter() = %q, want %q", got, want)
	}
}

func TestBuildFilter_InactiveRow(t *testing.T) {
	s := DefaultState()
	s.Filters = []FilterRow{
		{Property: "deviceName", Operator: OpEq, Value: FilterValue{Raw: "test"}, Active: false},
	}
	got := s.BuildFilter()
	if got != "" {
		t.Errorf("BuildFilter() with inactive row = %q, want empty", got)
	}
}

func TestBuildFilter_EmptyProperty(t *testing.T) {
	s := DefaultState()
	s.Filters = []FilterRow{
		{Property: "", Operator: OpEq, Value: FilterValue{Raw: "test"}, Active: true},
	}
	got := s.BuildFilter()
	if got != "" {
		t.Errorf("BuildFilter() with empty property = %q, want empty", got)
	}
}

func TestBuildFilter_MultipleConditions(t *testing.T) {
	s := DefaultState()
	s.Filters = []FilterRow{
		{Property: "deviceName", Operator: OpStartsWith, Value: FilterValue{Raw: "WIN"}, Active: true},
		{Property: "isEncrypted", Operator: OpEq, Value: FilterValue{Raw: "true"}, Active: true},
	}
	got := s.BuildFilter()
	want := "startsWith(deviceName,'WIN') and isEncrypted eq true"
	if got != want {
		t.Errorf("BuildFilter() = %q, want %q", got, want)
	}
}

func TestBuildFilter_RelativeDate(t *testing.T) {
	fixed := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)
	old := nowFunc
	nowFunc = func() time.Time { return fixed }
	defer func() { nowFunc = old }()

	tests := []struct {
		name string
		fv   FilterValue
		want string
	}{
		{
			name: "7 days ago",
			fv:   FilterValue{IsRelative: true, RelativeN: 7, RelativeUnit: UnitDays},
			want: "2025-06-08T12:00:00Z",
		},
		{
			name: "24 hours ago",
			fv:   FilterValue{IsRelative: true, RelativeN: 24, RelativeUnit: UnitHours},
			want: "2025-06-14T12:00:00Z",
		},
		{
			name: "2 weeks ago",
			fv:   FilterValue{IsRelative: true, RelativeN: 2, RelativeUnit: UnitWeeks},
			want: "2025-06-01T12:00:00Z",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.fv.ToGraphString()
			if got != tt.want {
				t.Errorf("ToGraphString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildFilter_RelativeDateInFilter(t *testing.T) {
	fixed := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)
	old := nowFunc
	nowFunc = func() time.Time { return fixed }
	defer func() { nowFunc = old }()

	s := DefaultState()
	s.Filters = []FilterRow{
		{
			Property: "lastSyncDateTime",
			Operator: OpGe,
			Value:    FilterValue{IsRelative: true, RelativeN: 7, RelativeUnit: UnitDays},
			Active:   true,
		},
	}
	got := s.BuildFilter()
	want := "lastSyncDateTime ge 2025-06-08T12:00:00Z"
	if got != want {
		t.Errorf("BuildFilter() = %q, want %q", got, want)
	}
}

func TestFilterValue_ToDisplayString(t *testing.T) {
	tests := []struct {
		name string
		fv   FilterValue
		want string
	}{
		{"raw value", FilterValue{Raw: "hello"}, "hello"},
		{"1 day", FilterValue{IsRelative: true, RelativeN: 1, RelativeUnit: UnitDays}, "1 day ago"},
		{"7 days", FilterValue{IsRelative: true, RelativeN: 7, RelativeUnit: UnitDays}, "7 days ago"},
		{"1 hour", FilterValue{IsRelative: true, RelativeN: 1, RelativeUnit: UnitHours}, "1 hour ago"},
		{"3 hours", FilterValue{IsRelative: true, RelativeN: 3, RelativeUnit: UnitHours}, "3 hours ago"},
		{"1 week", FilterValue{IsRelative: true, RelativeN: 1, RelativeUnit: UnitWeeks}, "1 week ago"},
		{"2 weeks", FilterValue{IsRelative: true, RelativeN: 2, RelativeUnit: UnitWeeks}, "2 weeks ago"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.fv.ToDisplayString()
			if got != tt.want {
				t.Errorf("ToDisplayString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildPostBody(t *testing.T) {
	s := State{
		Resource:      "deviceCompliancePolicyStates",
		ReportAction:  "getDeviceNonComplianceReport",
		SelectedProps: []string{"DeviceName", "OS"},
		Filters: []FilterRow{
			{Property: "OS", Operator: OpEq, Value: FilterValue{Raw: "Windows"}, Active: true},
		},
		Top:        10,
		APIVersion: "beta",
	}

	body := s.BuildPostBody()

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(body), &parsed); err != nil {
		t.Fatalf("BuildPostBody() produced invalid JSON: %v", err)
	}

	if parsed["reportName"] != "getDeviceNonComplianceReport" {
		t.Errorf("reportName = %v, want %q", parsed["reportName"], "getDeviceNonComplianceReport")
	}

	sel, ok := parsed["select"].([]interface{})
	if !ok || len(sel) != 2 {
		t.Errorf("select = %v, want [DeviceName OS]", parsed["select"])
	}

	if parsed["filter"] == nil {
		t.Error("expected filter in POST body")
	}

	top, ok := parsed["top"].(float64)
	if !ok || top != 10 {
		t.Errorf("top = %v, want 10", parsed["top"])
	}
}

func TestBuildPostBody_Minimal(t *testing.T) {
	s := State{
		Resource:     "reports",
		ReportAction: "getDeviceReport",
		APIVersion:   "beta",
	}

	body := s.BuildPostBody()

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(body), &parsed); err != nil {
		t.Fatalf("BuildPostBody() produced invalid JSON: %v", err)
	}

	if parsed["reportName"] != "getDeviceReport" {
		t.Errorf("reportName = %v, want %q", parsed["reportName"], "getDeviceReport")
	}

	if _, ok := parsed["select"]; ok {
		t.Error("unexpected select in minimal POST body")
	}
	if _, ok := parsed["filter"]; ok {
		t.Error("unexpected filter in minimal POST body")
	}
}

func TestIsPostReport(t *testing.T) {
	s := DefaultState()
	if s.IsPostReport() {
		t.Error("DefaultState() should not be a POST report")
	}

	s.ReportAction = "getReport"
	if !s.IsPostReport() {
		t.Error("State with ReportAction should be a POST report")
	}
}

func TestIsNonStringLiteral(t *testing.T) {
	tests := []struct {
		val  string
		want bool
	}{
		{"true", true},
		{"false", true},
		{"True", true},
		{"FALSE", true},
		{"null", true},
		{"42", true},
		{"-7", true},
		{"3.14", true},
		{"hello", false},
		{"", false},
		{"123abc", false},
	}

	for _, tt := range tests {
		t.Run(tt.val, func(t *testing.T) {
			if got := isNonStringLiteral(tt.val); got != tt.want {
				t.Errorf("isNonStringLiteral(%q) = %v, want %v", tt.val, got, tt.want)
			}
		})
	}
}

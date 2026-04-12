package schema

// Schema is the top-level container for the Intune resource schema.
type Schema struct {
	Version   string     `json:"version"`
	Resources []Resource `json:"resources"`
}

// Resource represents a single Intune Graph API resource endpoint.
type Resource struct {
	ID               string         `json:"id"`
	DisplayName      string         `json:"displayName"`
	Endpoint         string         `json:"endpoint"`
	Category         string         `json:"category"`
	ApiVersion       string         `json:"apiVersion"`
	Permissions      []string       `json:"permissions"`
	WritePermissions []string       `json:"writePermissions"`
	Actions          []Action       `json:"actions"`
	Properties       []Property     `json:"properties"`
	IsSingleton      bool           `json:"isSingleton,omitempty"`
	IsPostReport     bool           `json:"isPostReport,omitempty"`
	ReportActions    []ReportAction `json:"reportActions,omitempty"`
}

// Property describes a single property on a resource.
type Property struct {
	Name         string   `json:"name"`
	Type         string   `json:"type"`
	Filterable   bool     `json:"filterable"`
	Selectable   bool     `json:"selectable"`
	Description  string   `json:"description"`
	EnumValues   []string `json:"enumValues,omitempty"`
	RelativeDate bool     `json:"relativeDate,omitempty"`
	Expandable   bool     `json:"expandable,omitempty"`
}

// Action represents a remediation action available on result rows.
type Action struct {
	ID              string `json:"id"`
	Label           string `json:"label"`
	Method          string `json:"method"`
	Path            string `json:"path"`
	RequiresConfirm bool   `json:"requiresConfirm"`
}

// ReportAction represents a POST-based report action with its own properties.
type ReportAction struct {
	ID         string     `json:"id"`
	Label      string     `json:"label"`
	Method     string     `json:"method,omitempty"`
	Path       string     `json:"path"`
	Properties []Property `json:"properties,omitempty"`
}

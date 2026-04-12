package app

// AppMode represents the top-level application mode.
type AppMode int

const (
	ModeQuery     AppMode = iota // F1 -- build + run queries
	ModeLibrary                  // F2 -- browse + run saved queries
	ModeWorkspace                // F3 -- manage open tabs
	ModeHistory                  // F4 -- browse query history
)

// String returns the human-readable name of the mode.
func (m AppMode) String() string {
	switch m {
	case ModeQuery:
		return "Query"
	case ModeLibrary:
		return "Library"
	case ModeWorkspace:
		return "Workspace"
	case ModeHistory:
		return "History"
	default:
		return "Unknown"
	}
}

// FocusPane represents which pane has keyboard focus.
type FocusPane int

const (
	FocusSidebar FocusPane = iota
	FocusBuilder
	FocusOutput
)

// String returns the human-readable name of the focused pane.
func (f FocusPane) String() string {
	switch f {
	case FocusSidebar:
		return "Sidebar"
	case FocusBuilder:
		return "Builder"
	case FocusOutput:
		return "Output"
	default:
		return "Unknown"
	}
}

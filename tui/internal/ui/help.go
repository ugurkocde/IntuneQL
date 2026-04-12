package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// HelpToggleMsg is sent when the help overlay is toggled.
type HelpToggleMsg struct{}

// HelpModel is the help overlay showing all keybindings.
type HelpModel struct {
	active    bool
	width     int
	height    int
	scrollOff int
}

// NewHelp creates a new HelpModel.
func NewHelp() HelpModel {
	return HelpModel{}
}

func (m HelpModel) Init() tea.Cmd { return nil }

func (m HelpModel) Update(msg tea.Msg) (HelpModel, tea.Cmd) {
	if !m.active {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "?", "esc":
			m.active = false
			m.scrollOff = 0
			return m, nil
		case "up", "k":
			if m.scrollOff > 0 {
				m.scrollOff--
			}
		case "down", "j":
			m.scrollOff++
		}
	}
	return m, nil
}

func (m HelpModel) View() string {
	if !m.active {
		return ""
	}

	bindings := []struct {
		section string
		keys    []struct{ key, desc string }
	}{
		{
			section: "Navigation",
			keys: []struct{ key, desc string }{
				{"F1 / Q", "Query Builder mode"},
				{"F2 / L", "Library mode"},
				{"F3 / W", "Workspace mode"},
				{"F4 / H", "Query History"},
				{"Tab", "Cycle pane focus"},
				{"Shift+Tab", "Reverse cycle pane focus"},
				{"Esc", "Move focus to sidebar"},
				{"Up/Down, j/k", "Move cursor"},
				{"Left/Right, h/l", "Navigate / scroll"},
			},
		},
		{
			section: "Query Builder",
			keys: []struct{ key, desc string }{
				{"Space", "Toggle property selection"},
				{"a", "Select all properties"},
				{"x", "Deselect all properties"},
				{"Ctrl+J", "Toggle $select / $filter section"},
				{"n", "Add new filter row"},
				{"d", "Delete current filter row"},
				{"Enter", "Edit filter field / expand category"},
				{"s", "Save as personal query"},
				{"7d / 24h / 2w", "Relative date syntax in filter values"},
			},
		},
		{
			section: "Output Pane (right panel)",
			keys: []struct{ key, desc string }{
				{"c", "Copy URL to clipboard"},
				{"p", "Copy as PowerShell snippet"},
				{"j/k", "Scroll content"},
			},
		},
		{
			section: "Query Execution",
			keys: []struct{ key, desc string }{
				{"F5", "Run current query"},
				{"Ctrl+K", "AI query (coming soon)"},
			},
		},
		{
			section: "Tabs",
			keys: []struct{ key, desc string }{
				{"Ctrl+P", "Tab menu (rename, close, duplicate)"},
				{"Ctrl+T", "New tab"},
				{"Ctrl+W", "Close current tab (confirm twice)"},
				{"Ctrl+Tab", "Next tab"},
				{"Ctrl+1-8", "Jump to tab by number"},
				{"Alt+]", "Next tab (terminal-safe)"},
				{"Alt+[", "Previous tab (terminal-safe)"},
			},
		},
		{
			section: "Results Viewer",
			keys: []struct{ key, desc string }{
				{"Enter", "View row details"},
				{"Esc", "Close results"},
				{"/", "Filter results"},
				{"e", "Export results"},
				{"a", "Actions on selected row"},
				{"Space", "Toggle row selection"},
				{"Shift+A", "Select/deselect all rows"},
			},
		},
		{
			section: "Library",
			keys: []struct{ key, desc string }{
				{"Enter", "Expand category / Run query"},
				{"e", "Load query into builder"},
				{"d", "Delete personal query"},
				{"/", "Search queries (name, desc, tags)"},
			},
		},
		{
			section: "History",
			keys: []struct{ key, desc string }{
				{"Enter", "Run selected query"},
				{"e", "Load query into builder"},
				{"d", "Delete history entry"},
				{"/", "Search history"},
			},
		},
		{
			section: "General",
			keys: []struct{ key, desc string }{
				{"?", "Toggle this help"},
				{"Ctrl+C", "Quit"},
				{":q", "Quit via command line"},
				{":run", "Run query via command line"},
				{":copy", "Copy query URL to clipboard"},
				{":copyps", "Copy as PowerShell snippet"},
				{":signin", "Sign in to Microsoft Graph"},
				{":signout", "Sign out and clear token"},
				{":clearcache", "Clear all cached data"},
				{":update", "Update IntuneQL to latest version"},
				{":help", "Show this help"},
			},
		},
	}

	keyWidth := 20
	descWidth := 36

	var allLines []string
	allLines = append(allLines, lipgloss.NewStyle().Bold(true).Foreground(ColorYellow).Background(ColorSurface).Render("IntuneQL Keybindings"))
	allLines = append(allLines, "")

	for _, section := range bindings {
		allLines = append(allLines, lipgloss.NewStyle().Foreground(ColorYellow).Background(ColorSurface).Bold(true).Render(section.section))
		for _, kb := range section.keys {
			keyStr := lipgloss.NewStyle().Foreground(ColorCyan).Background(ColorSurface).Width(keyWidth).Render(kb.key)
			descStr := lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorSurface).Width(descWidth).Render(kb.desc)
			allLines = append(allLines, "  "+keyStr+descStr)
		}
		allLines = append(allLines, "")
	}

	allLines = append(allLines, lipgloss.NewStyle().Foreground(ColorAmber).Background(ColorSurface).Bold(true).Render("Preview Release"))
	allLines = append(allLines, lipgloss.NewStyle().Foreground(ColorSecondary).Background(ColorSurface).Render("This is an early preview. Feedback, ideas, and bug reports are welcome!"))
	allLines = append(allLines, lipgloss.NewStyle().Foreground(ColorCyan).Background(ColorSurface).Render("https://github.com/ugurkocde/IntuneQL/issues"))
	allLines = append(allLines, "")
	allLines = append(allLines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSurface).Render("Press ? or Esc to close"))

	// Apply scroll.
	maxVisible := m.height - 6
	if maxVisible < 10 {
		maxVisible = 10
	}
	if m.scrollOff > len(allLines)-maxVisible {
		m.scrollOff = len(allLines) - maxVisible
	}
	if m.scrollOff < 0 {
		m.scrollOff = 0
	}
	endIdx := m.scrollOff + maxVisible
	if endIdx > len(allLines) {
		endIdx = len(allLines)
	}

	content := strings.Join(allLines[m.scrollOff:endIdx], "\n")

	modalWidth := keyWidth + descWidth + 8
	if modalWidth > m.width-4 {
		modalWidth = m.width - 4
	}

	return StyleModal.
		Width(modalWidth).
		Render(content)
}

// --- Setters ---

// SetActive shows or hides the help overlay.
func (m *HelpModel) SetActive(a bool) { m.active = a }

// IsActive returns whether help is visible.
func (m HelpModel) IsActive() bool { return m.active }

// Toggle flips the active state.
func (m *HelpModel) Toggle() { m.active = !m.active }

// SetSize stores terminal dimensions for layout.
func (m *HelpModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

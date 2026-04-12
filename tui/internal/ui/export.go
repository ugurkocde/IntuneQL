package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// ExportFormat identifies the chosen export format.
type ExportFormat int

const (
	ExportCSV ExportFormat = iota
	ExportJSON
	ExportPowerShell
	ExportCURL
	ExportRawURL
)

// ExportChosenMsg is sent when the user selects an export format.
type ExportChosenMsg struct {
	Format ExportFormat
}

// ExportCancelMsg is sent when the user cancels the export modal.
type ExportCancelMsg struct{}

// exportOption pairs a format with display labels.
type exportOption struct {
	format  ExportFormat
	key     string
	label   string
	hint    string
}

var exportOptions = []exportOption{
	{ExportCSV, "c", "CSV file", "-> ~/intuneql-...csv"},
	{ExportJSON, "n", "JSON file", "-> ~/intuneql-...json"},
	{ExportPowerShell, "p", "PowerShell", "-> clipboard"},
	{ExportCURL, "u", "cURL", "-> clipboard"},
	{ExportRawURL, "r", "Raw URL", "-> clipboard"},
}

// ExportModel is the export modal overlay.
type ExportModel struct {
	active bool
	cursor int
	width  int
	height int
}

// NewExport creates a new ExportModel.
func NewExport() ExportModel {
	return ExportModel{}
}

func (m ExportModel) Init() tea.Cmd { return nil }

func (m ExportModel) Update(msg tea.Msg) (ExportModel, tea.Cmd) {
	if !m.active {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "j", "down":
			if m.cursor < len(exportOptions)-1 {
				m.cursor++
			}
			return m, nil
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case "enter":
			if m.cursor < len(exportOptions) {
				opt := exportOptions[m.cursor]
				m.active = false
				return m, func() tea.Msg { return ExportChosenMsg{Format: opt.format} }
			}
		case "c":
			m.active = false
			return m, func() tea.Msg { return ExportChosenMsg{Format: ExportCSV} }
		case "p":
			m.active = false
			return m, func() tea.Msg { return ExportChosenMsg{Format: ExportPowerShell} }
		case "u":
			m.active = false
			return m, func() tea.Msg { return ExportChosenMsg{Format: ExportCURL} }
		case "r":
			m.active = false
			return m, func() tea.Msg { return ExportChosenMsg{Format: ExportRawURL} }
		case "n":
			m.active = false
			return m, func() tea.Msg { return ExportChosenMsg{Format: ExportJSON} }
		case "esc":
			m.active = false
			return m, func() tea.Msg { return ExportCancelMsg{} }
		}
	}
	return m, nil
}

func (m ExportModel) View() string {
	if !m.active {
		return ""
	}

	title := lipgloss.NewStyle().Bold(true).Foreground(ColorPurple).Background(ColorSurface).
		Render("Export Results")

	var lines []string
	lines = append(lines, title)
	lines = append(lines, "")

	for i, opt := range exportOptions {
		indicator := "  "
		keyStyle := lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorSurface)
		labelStyle := lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorSurface)
		if i == m.cursor {
			indicator = "> "
			keyStyle = lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorSurface).Bold(true)
			labelStyle = lipgloss.NewStyle().Foreground(ColorBright).Background(ColorSurface).Bold(true)
		}
		hintStyle := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSurface)

		line := lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorSurface).Render(indicator) +
			keyStyle.Render("["+opt.key+"] ") +
			labelStyle.Render(fmt.Sprintf("%-12s", opt.label)) +
			hintStyle.Render(" "+opt.hint)
		lines = append(lines, line)
	}

	lines = append(lines, "")
	lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSurface).
		Render("  j/k navigate  enter select  esc cancel"))

	content := lipgloss.JoinVertical(lipgloss.Left, lines...)

	return StyleModal.
		Width(46).
		Render(content)
}

// --- Setters ---

// SetActive shows or hides the export modal.
func (m *ExportModel) SetActive(a bool) {
	m.active = a
	if a {
		m.cursor = 0
	}
}

// IsActive returns whether the modal is visible.
func (m ExportModel) IsActive() bool { return m.active }

// SetSize stores the terminal dimensions for centering.
func (m *ExportModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

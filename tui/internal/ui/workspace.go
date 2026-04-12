package ui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// WorkspaceTab represents a single tab in the workspace.
type WorkspaceTab struct {
	ID   string
	Name string
}

// WorkspaceSelectMsg is sent when a tab is selected.
type WorkspaceSelectMsg struct {
	Index int
}

// WorkspaceCloseTabMsg is sent when a tab is closed.
type WorkspaceCloseTabMsg struct {
	Index int
}

// WorkspaceRenameMsg is sent when a tab is renamed.
type WorkspaceRenameMsg struct {
	Index   int
	NewName string
}

// WorkspaceNewTabMsg is sent when a new tab is requested.
type WorkspaceNewTabMsg struct{}

// WorkspaceModel is the workspace management view (F4).
type WorkspaceModel struct {
	tabs     []WorkspaceTab
	cursor   int
	renaming bool
	input    textinput.Model
	width    int
	height   int
}

// NewWorkspace creates a new WorkspaceModel.
func NewWorkspace() WorkspaceModel {
	ti := textinput.New()
	ti.Prompt = "Name: "
	ti.CharLimit = 32
	styles := textinput.DefaultStyles(true)
	styles.Focused.Prompt = lipgloss.NewStyle().Foreground(ColorPurple).Background(ColorBg)
	styles.Focused.Text = lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg)
	ti.SetStyles(styles)

	return WorkspaceModel{
		input: ti,
	}
}

func (m WorkspaceModel) Init() tea.Cmd { return nil }

func (m WorkspaceModel) Update(msg tea.Msg) (WorkspaceModel, tea.Cmd) {
	if m.renaming {
		return m.updateRename(msg)
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.tabs)-1 {
				m.cursor++
			}
		case "enter":
			if m.cursor < len(m.tabs) {
				idx := m.cursor
				return m, func() tea.Msg { return WorkspaceSelectMsg{Index: idx} }
			}
		case "n":
			return m, func() tea.Msg { return WorkspaceNewTabMsg{} }
		case "r":
			if m.cursor < len(m.tabs) {
				m.renaming = true
				m.input.SetValue(m.tabs[m.cursor].Name)
				return m, m.input.Focus()
			}
		case "d", "delete":
			if m.cursor < len(m.tabs) && len(m.tabs) > 1 {
				idx := m.cursor
				return m, func() tea.Msg { return WorkspaceCloseTabMsg{Index: idx} }
			}
		}
	}
	return m, nil
}

func (m WorkspaceModel) updateRename(msg tea.Msg) (WorkspaceModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			newName := m.input.Value()
			idx := m.cursor
			m.renaming = false
			m.input.Blur()
			if newName != "" {
				return m, func() tea.Msg {
					return WorkspaceRenameMsg{Index: idx, NewName: newName}
				}
			}
			return m, nil
		case "esc":
			m.renaming = false
			m.input.Blur()
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m WorkspaceModel) View() string {
	var lines []string

	lines = append(lines, StyleSectionLabel.Render("Workspace -- Open Tabs"))
	lines = append(lines, "")
	lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render(
		"  n=new  r=rename  d=close  enter=switch"))
	lines = append(lines, "")

	contentWidth := m.width - 6

	for i, tab := range m.tabs {
		label := fmt.Sprintf("  %d. %s", i+1, tab.Name)
		isCursor := i == m.cursor

		if m.renaming && isCursor {
			lines = append(lines, "  "+m.input.View())
		} else if isCursor {
			lines = append(lines, StyleSelected.Width(contentWidth).Render(
				truncate(label, contentWidth),
			))
		} else {
			lines = append(lines, lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Width(contentWidth).Render(
				truncate(label, contentWidth),
			))
		}
	}

	if len(m.tabs) == 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("  (no tabs open)"))
	}

	content := strings.Join(lines, "\n")
	return StyleFocusBorder.Width(m.width).Height(m.height).Render(fillBg(content, m.width-2))
}

// ViewSidebarContent renders the tab list for embedding in the sidebar (no border).
func (m WorkspaceModel) ViewSidebarContent(contentWidth, maxHeight int) string {
	var lines []string

	for i, tab := range m.tabs {
		label := fmt.Sprintf("%d. %s", i+1, tab.Name)
		isCursor := i == m.cursor

		if m.renaming && isCursor {
			lines = append(lines, m.input.View())
		} else if isCursor {
			lines = append(lines, StyleSelected.Width(contentWidth).Render(
				truncate(label, contentWidth),
			))
		} else {
			lines = append(lines, lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorSidebarBg).Width(contentWidth).Render(
				truncate(label, contentWidth),
			))
		}

		if i >= maxHeight-1 {
			break
		}
	}

	if len(m.tabs) == 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg).Render("(no tabs open)"))
	}

	return strings.Join(lines, "\n")
}

// ViewDetail renders the workspace detail/actions pane for the main content area.
func (m WorkspaceModel) ViewDetail(width, height int) string {
	contentWidth := width - 2

	var lines []string

	lines = append(lines, StyleSectionLabel.Render("Workspace"))
	lines = append(lines, "")

	if m.cursor < len(m.tabs) {
		tab := m.tabs[m.cursor]
		lines = append(lines, StyleSectionLabel.Render("Selected Tab"))
		lines = append(lines, "")
		lines = append(lines, StyleSectionLabel.Render("  Name:  ")+
			lipgloss.NewStyle().Foreground(ColorCyan).Background(ColorBg).Render(tab.Name))
		lines = append(lines, StyleSectionLabel.Render("  Index: ")+
			lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(
				fmt.Sprintf("%d of %d", m.cursor+1, len(m.tabs))))
	} else {
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("No tab selected"))
	}

	lines = append(lines, "")
	lines = append(lines, StyleSectionLabel.Render("Actions"))
	lines = append(lines, "")
	lines = append(lines, lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorBg).Render("  [Enter]  Switch to tab"))
	lines = append(lines, lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorBg).Render("  [n]      New tab"))
	lines = append(lines, lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorBg).Render("  [r]      Rename tab"))
	lines = append(lines, lipgloss.NewStyle().Foreground(ColorRed).Background(ColorBg).Render("  [d]      Close tab"))

	content := strings.Join(lines, "\n")
	return StyleFocusBorder.Width(width).Height(height).Render(fillBg(content, contentWidth))
}

// --- Setters ---

// SetTabs populates the tab list.
func (m *WorkspaceModel) SetTabs(tabs []WorkspaceTab) {
	m.tabs = tabs
	if m.cursor >= len(tabs) && len(tabs) > 0 {
		m.cursor = len(tabs) - 1
	}
}

// StartRename programmatically enters rename mode for the current tab.
func (m *WorkspaceModel) StartRename() tea.Cmd {
	if len(m.tabs) == 0 {
		return nil
	}
	m.renaming = true
	m.input.SetValue(m.tabs[m.cursor].Name)
	return m.input.Focus()
}

// SetSize sets the view dimensions.
func (m *WorkspaceModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// TabMenuAction identifies which action the user picked.
type TabMenuAction int

const (
	TabMenuRename TabMenuAction = iota
	TabMenuClose
	TabMenuCloseOthers
	TabMenuDuplicate
	TabMenuNew
	TabMenuMoveLeft
	TabMenuMoveRight
)

// TabMenuActionMsg is sent when the user picks a tab action.
type TabMenuActionMsg struct {
	Action TabMenuAction
}

// TabMenuCancelMsg is sent when the user dismisses the tab menu.
type TabMenuCancelMsg struct{}

// TabMenuModel is the tab action menu modal overlay.
type TabMenuModel struct {
	active  bool
	tabName string
	width   int
	height  int
}

// NewTabMenu creates a new TabMenuModel.
func NewTabMenu() TabMenuModel {
	return TabMenuModel{}
}

func (m TabMenuModel) Init() tea.Cmd { return nil }

func (m TabMenuModel) Update(msg tea.Msg) (TabMenuModel, tea.Cmd) {
	if !m.active {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "r":
			m.active = false
			return m, func() tea.Msg { return TabMenuActionMsg{Action: TabMenuRename} }
		case "c":
			m.active = false
			return m, func() tea.Msg { return TabMenuActionMsg{Action: TabMenuClose} }
		case "o":
			m.active = false
			return m, func() tea.Msg { return TabMenuActionMsg{Action: TabMenuCloseOthers} }
		case "d":
			m.active = false
			return m, func() tea.Msg { return TabMenuActionMsg{Action: TabMenuDuplicate} }
		case "n":
			m.active = false
			return m, func() tea.Msg { return TabMenuActionMsg{Action: TabMenuNew} }
		case "left", "h":
			m.active = false
			return m, func() tea.Msg { return TabMenuActionMsg{Action: TabMenuMoveLeft} }
		case "right", "l":
			m.active = false
			return m, func() tea.Msg { return TabMenuActionMsg{Action: TabMenuMoveRight} }
		case "esc":
			m.active = false
			return m, func() tea.Msg { return TabMenuCancelMsg{} }
		}
	}
	return m, nil
}

func (m TabMenuModel) View() string {
	if !m.active {
		return ""
	}

	s := lipgloss.NewStyle().Background(ColorSurface)

	title := lipgloss.NewStyle().
		Foreground(ColorPurple).
		Background(ColorSurface).
		Bold(true).
		Render("Tab: " + m.tabName)

	items := []struct{ key, label string }{
		{"r", "Rename"},
		{"d", "Duplicate"},
		{"c", "Close"},
		{"o", "Close Other Tabs"},
		{"n", "New Tab"},
		{"</>", "Move Left / Right"},
	}

	var lines []string
	lines = append(lines, title)
	lines = append(lines, s.Render(""))

	for _, item := range items {
		key := lipgloss.NewStyle().
			Foreground(ColorGreen).
			Background(ColorSurface).
			Render("[" + item.key + "]")
		label := s.Foreground(ColorPrimary).Render(item.label)
		sp := lipgloss.NewStyle().Background(ColorSurface).Render(" ")
		lines = append(lines, key+sp+label)
	}

	lines = append(lines, s.Render(""))
	lines = append(lines, lipgloss.NewStyle().
		Foreground(ColorDim).
		Background(ColorSurface).
		Render("Esc to cancel"))

	content := lipgloss.JoinVertical(lipgloss.Left, lines...)

	return StyleModal.
		Width(36).
		Render(content)
}

// SetActive shows or hides the tab menu.
func (m *TabMenuModel) SetActive(a bool) { m.active = a }

// IsActive returns whether the tab menu is visible.
func (m TabMenuModel) IsActive() bool { return m.active }

// SetTabName sets the tab name shown in the menu title.
func (m *TabMenuModel) SetTabName(name string) { m.tabName = name }

// SetSize stores the terminal dimensions for centering.
func (m *TabMenuModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

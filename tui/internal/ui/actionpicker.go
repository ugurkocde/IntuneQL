package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/ugurkocde/IntuneQL/internal/schema"

	tea "charm.land/bubbletea/v2"
)

// ActionConfirmedMsg is sent when the user confirms an action on a device.
type ActionConfirmedMsg struct {
	ActionID   string
	DeviceID   string
	DeviceName string
}

// ActionCompleteMsg is sent when an action execution finishes.
type ActionCompleteMsg struct {
	ActionID   string
	DeviceName string
	Error      error
}

// ActionPickerModel is a modal overlay that lets the user pick a device action.
type ActionPickerModel struct {
	active       bool
	actions      []schema.Action
	cursor       int
	deviceID     string
	deviceName   string
	confirming   bool
	confirmInput string
	width        int
	height       int
}

// NewActionPicker creates a new ActionPickerModel.
func NewActionPicker() ActionPickerModel {
	return ActionPickerModel{}
}

// Open activates the picker with the given actions and device context.
func (m *ActionPickerModel) Open(actions []schema.Action, deviceID, deviceName string) {
	m.active = true
	m.actions = actions
	m.cursor = 0
	m.deviceID = deviceID
	m.deviceName = deviceName
	m.confirming = false
	m.confirmInput = ""
}

// Close deactivates the picker.
func (m *ActionPickerModel) Close() {
	m.active = false
	m.confirming = false
	m.confirmInput = ""
}

// IsActive returns whether the picker is visible.
func (m ActionPickerModel) IsActive() bool { return m.active }

// SetSize stores the terminal dimensions for centering.
func (m *ActionPickerModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

// Update handles key input for the action picker.
func (m ActionPickerModel) Update(msg tea.Msg) (ActionPickerModel, tea.Cmd) {
	if !m.active {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		key := msg.String()

		if m.confirming {
			switch key {
			case "esc":
				m.confirming = false
				m.confirmInput = ""
				return m, nil
			case "enter":
				if m.confirmInput == "YES" {
					action := m.actions[m.cursor]
					m.active = false
					m.confirming = false
					m.confirmInput = ""
					return m, func() tea.Msg {
						return ActionConfirmedMsg{
							ActionID:   action.ID,
							DeviceID:   m.deviceID,
							DeviceName: m.deviceName,
						}
					}
				}
				return m, nil
			case "backspace":
				if len(m.confirmInput) > 0 {
					m.confirmInput = m.confirmInput[:len(m.confirmInput)-1]
				}
				return m, nil
			default:
				if len(key) == 1 {
					m.confirmInput += key
				}
				return m, nil
			}
		}

		switch key {
		case "esc":
			m.active = false
			return m, nil
		case "j", "down":
			if m.cursor < len(m.actions)-1 {
				m.cursor++
			}
			return m, nil
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case "enter":
			if len(m.actions) == 0 {
				return m, nil
			}
			action := m.actions[m.cursor]
			if action.RequiresConfirm {
				m.confirming = true
				m.confirmInput = ""
				return m, nil
			}
			m.active = false
			return m, func() tea.Msg {
				return ActionConfirmedMsg{
					ActionID:   action.ID,
					DeviceID:   m.deviceID,
					DeviceName: m.deviceName,
				}
			}
		}
	}
	return m, nil
}

// View renders the action picker modal overlay.
func (m ActionPickerModel) View() string {
	if !m.active {
		return ""
	}

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorPurple).
		Background(ColorSurface)

	itemStyle := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Background(ColorSurface)

	cursorStyle := lipgloss.NewStyle().
		Foreground(ColorGreen).
		Background(ColorSurface).
		Bold(true)

	dimStyle := lipgloss.NewStyle().
		Foreground(ColorDim).
		Background(ColorSurface)

	warnStyle := lipgloss.NewStyle().
		Foreground(ColorYellow).
		Background(ColorSurface)

	name := m.deviceName
	if name == "" {
		name = m.deviceID
	}

	var b strings.Builder

	b.WriteString(titleStyle.Render(fmt.Sprintf("Action on %s", name)))
	b.WriteString("\n\n")

	for i, action := range m.actions {
		indicator := "  "
		style := itemStyle
		if i == m.cursor {
			indicator = "> "
			style = cursorStyle
		}
		label := action.Label
		if action.RequiresConfirm {
			label += " (!)"
		}
		b.WriteString(style.Render(indicator + label))
		b.WriteString("\n")
	}

	if m.confirming && m.cursor < len(m.actions) {
		action := m.actions[m.cursor]
		b.WriteString("\n")
		b.WriteString(warnStyle.Render(fmt.Sprintf("Type YES to confirm %s:", action.Label)))
		b.WriteString("\n")

		inputStyle := lipgloss.NewStyle().
			Foreground(ColorBright).
			Background(ColorBorder).
			PaddingLeft(1).
			PaddingRight(1)
		inputText := m.confirmInput + "_"
		// Pad to a minimum width so the field looks like an input box.
		for len(inputText) < 20 {
			inputText += " "
		}
		b.WriteString(lipgloss.NewStyle().Background(ColorSurface).Render("  "))
		b.WriteString(inputStyle.Render(inputText))
	} else {
		b.WriteString("\n")
		b.WriteString(dimStyle.Render("j/k navigate  enter select  esc cancel"))
	}

	return StyleModal.
		Width(46).
		Render(b.String())
}

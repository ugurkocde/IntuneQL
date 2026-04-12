package ui

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// CmdLineSubmitMsg is sent when the user presses Enter in the command line.
type CmdLineSubmitMsg struct {
	Command string
}

// CmdLineCancelMsg is sent when the user presses Esc in the command line.
type CmdLineCancelMsg struct{}

// CmdLineModel is the vim-style command line rendered at the very bottom.
type CmdLineModel struct {
	input  textinput.Model
	active bool
	width  int
	hint   string // optional hint text shown when inactive
}

// NewCmdLine creates a new CmdLineModel.
func NewCmdLine() CmdLineModel {
	ti := textinput.New()
	ti.Prompt = ": "
	ti.CharLimit = 256
	styles := textinput.DefaultStyles(true)
	styles.Focused.Prompt = lipgloss.NewStyle().Foreground(ColorPurple).Background(ColorBg).Bold(true)
	styles.Focused.Text = lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg)
	styles.Cursor.Color = ColorPurple
	ti.SetStyles(styles)

	return CmdLineModel{
		input: ti,
	}
}

func (m CmdLineModel) Init() tea.Cmd { return nil }

func (m CmdLineModel) Update(msg tea.Msg) (CmdLineModel, tea.Cmd) {
	if !m.active {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			cmd := m.input.Value()
			m.input.SetValue("")
			m.active = false
			m.input.Blur()
			return m, func() tea.Msg { return CmdLineSubmitMsg{Command: cmd} }
		case "esc":
			m.input.SetValue("")
			m.active = false
			m.input.Blur()
			return m, func() tea.Msg { return CmdLineCancelMsg{} }
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m CmdLineModel) View() string {
	style := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Background(ColorBg).
		Width(m.width)

	if m.active {
		return style.Render(m.input.View())
	}

	prompt := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render(":")
	if m.hint != "" {
		prompt += " " + lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render(m.hint)
	}
	return style.Render(prompt)
}

// Activate puts the command line into input mode.
func (m *CmdLineModel) Activate() tea.Cmd {
	m.active = true
	m.input.SetValue("")
	return m.input.Focus()
}

// IsActive returns whether the command line is in input mode.
func (m CmdLineModel) IsActive() bool { return m.active }

// SetWidth sets the rendering width.
func (m *CmdLineModel) SetWidth(w int) {
	m.width = w
	m.input.SetWidth(w - 2)
}

// SetHint sets the hint text shown when the command line is inactive.
func (m *CmdLineModel) SetHint(h string) { m.hint = h }

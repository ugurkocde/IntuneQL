package ui

import (
	"strings"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/ugurkocde/IntuneQL/internal/query"
)

func friendlyAIError(raw string) string {
	lower := strings.ToLower(raw)
	switch {
	case strings.Contains(lower, "connection refused"):
		return "Cannot reach Ollama. Is it running? (ollama serve)"
	case strings.Contains(lower, "timeout") || strings.Contains(lower, "deadline exceeded"):
		return "AI request timed out. Try a shorter query or check Ollama."
	case strings.Contains(lower, "model") && strings.Contains(lower, "not found"):
		return "AI model not found. Run: ollama pull llama3.2"
	case strings.Contains(lower, "could not generate a valid query"):
		return "Could not understand request. Try rephrasing."
	default:
		if len(raw) > 80 {
			return raw[:77] + "..."
		}
		return raw
	}
}

// AIQuerySubmitMsg is sent when the user presses Enter in the AI bar.
type AIQuerySubmitMsg struct {
	Text string
}

// AIBarCloseMsg is sent when the user presses Esc in the AI bar.
type AIBarCloseMsg struct{}

// AIQueryResultMsg is sent by the parent when Ollama responds.
type AIQueryResultMsg struct {
	State *query.State // nil if generation failed
	Error error
}

// AIBarState describes the current state of the AI bar.
type AIBarState int

const (
	AIBarInactive AIBarState = iota
	AIBarInput
	AIBarLoading
	AIBarError
	AIBarSuccess
)

// AIBarModel is the AI query input bar above the status bar.
type AIBarModel struct {
	input    textinput.Model
	spin     spinner.Model
	state    AIBarState
	errMsg   string
	lastText string
	width    int
}

// NewAIBar creates a new AIBarModel.
func NewAIBar() AIBarModel {
	ti := textinput.New()
	ti.Prompt = ""
	ti.Placeholder = "describe your query in natural language..."
	ti.CharLimit = 512
	styles := textinput.DefaultStyles(true)
	styles.Focused.Text = lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg)
	styles.Cursor.Color = ColorPurple
	ti.SetStyles(styles)

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = StyleAILoading

	return AIBarModel{
		input: ti,
		spin:  sp,
		state: AIBarInactive,
	}
}

func (m AIBarModel) Init() tea.Cmd { return nil }

func (m AIBarModel) Update(msg tea.Msg) (AIBarModel, tea.Cmd) {
	switch m.state {
	case AIBarInactive:
		return m, nil

	case AIBarInput:
		return m.updateInput(msg)

	case AIBarLoading:
		return m.updateLoading(msg)

	case AIBarError:
		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch msg.String() {
			case "esc":
				m.state = AIBarInactive
				m.errMsg = ""
				m.input.Blur()
				return m, func() tea.Msg { return AIBarCloseMsg{} }
			default:
				// Any key returns to input mode.
				m.state = AIBarInput
				m.errMsg = ""
				m.input.SetValue("")
				return m, m.input.Focus()
			}
		}

	case AIBarSuccess:
		// Auto-close: parent handles transitioning back.
		m.state = AIBarInactive
		return m, func() tea.Msg { return AIBarCloseMsg{} }
	}

	return m, nil
}

func (m AIBarModel) updateInput(msg tea.Msg) (AIBarModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			text := m.input.Value()
			if text == "" {
				return m, nil
			}
			m.lastText = text
			m.state = AIBarLoading
			m.input.Blur()
			return m, tea.Batch(
				m.spin.Tick,
				func() tea.Msg { return AIQuerySubmitMsg{Text: text} },
			)
		case "esc":
			m.state = AIBarInactive
			m.input.SetValue("")
			m.input.Blur()
			return m, func() tea.Msg { return AIBarCloseMsg{} }
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m AIBarModel) updateLoading(msg tea.Msg) (AIBarModel, tea.Cmd) {
	switch msg := msg.(type) {
	case AIQueryResultMsg:
		if msg.Error != nil {
			m.state = AIBarError
			m.errMsg = msg.Error.Error()
			return m, nil
		}
		m.state = AIBarSuccess
		return m, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	case tea.KeyPressMsg:
		if msg.String() == "esc" {
			m.state = AIBarInactive
			m.input.Blur()
			return m, func() tea.Msg { return AIBarCloseMsg{} }
		}
	}
	return m, nil
}

func (m AIBarModel) View() string {
	if m.state == AIBarInactive {
		return ""
	}

	prompt := StyleAIPrompt.Render("AI > ")

	var content string
	switch m.state {
	case AIBarInput:
		content = prompt + m.input.View()

	case AIBarLoading:
		queryText := m.lastText
		maxQueryLen := m.width - 30
		if maxQueryLen > 0 && len(queryText) > maxQueryLen {
			queryText = queryText[:maxQueryLen] + "..."
		}
		content = prompt +
			lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(queryText) +
			"    " +
			m.spin.View() + " " +
			StyleAILoading.Render("Thinking...")

	case AIBarError:
		content = prompt + StyleAIError.Render(friendlyAIError(m.errMsg))

	case AIBarSuccess:
		content = prompt + StyleAISuccess.Render("Query loaded -- review and press F5 to run")
	}

	return StyleAIBar.Width(m.width).Render(content)
}

// --- Public API ---

// SetActive activates or deactivates the AI bar.
func (m *AIBarModel) SetActive(active bool) tea.Cmd {
	if active {
		m.state = AIBarInput
		m.input.SetValue("")
		m.errMsg = ""
		return m.input.Focus()
	}
	m.state = AIBarInactive
	m.input.Blur()
	return nil
}

// SetLoading puts the AI bar into loading state.
func (m *AIBarModel) SetLoading(loading bool) {
	if loading {
		m.state = AIBarLoading
	}
}

// SetError puts the AI bar into error state with the given message.
func (m *AIBarModel) SetError(msg string) {
	m.state = AIBarError
	m.errMsg = msg
}

// SetSuccess puts the AI bar into success state (auto-closes).
func (m *AIBarModel) SetSuccess() {
	m.state = AIBarSuccess
}

// SetWidth sets the rendering width.
func (m *AIBarModel) SetWidth(w int) {
	m.width = w
	m.input.SetWidth(w - 10)
}

// IsActive returns whether the AI bar is visible.
func (m AIBarModel) IsActive() bool {
	return m.state != AIBarInactive
}

// State returns the current AI bar state.
func (m AIBarModel) State() AIBarState {
	return m.state
}

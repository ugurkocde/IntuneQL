package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// AuthState describes the current authentication status shown in the status bar.
type AuthState int

const (
	AuthDisconnected AuthState = iota
	AuthConnecting
	AuthConnected
)

// AIState describes the current AI/Ollama status shown in the status bar.
type AIState int

const (
	AIHidden   AIState = iota // Ollama not available -- show nothing
	AIIdle                    // connected, idle
	AIThinking                // generating query
	AILoaded                  // builder populated successfully
)

// StatusBarModel is the bottom status bar component.
type StatusBarModel struct {
	width        int
	mode         string
	resource     string
	propCnt      int
	filterCnt    int
	authState    AuthState
	authUser     string
	aiState      AIState
	message      string
	messageLevel string // "info", "success", "error", "warning"
	hints        string
}

// NewStatusBar creates a StatusBarModel with sensible defaults.
func NewStatusBar() StatusBarModel {
	return StatusBarModel{
		mode:      "Query",
		authState: AuthDisconnected,
		aiState:   AIHidden,
	}
}

func (m StatusBarModel) Init() tea.Cmd { return nil }

func (m StatusBarModel) Update(msg tea.Msg) (StatusBarModel, tea.Cmd) {
	return m, nil
}

var (
	styleBarMode = lipgloss.NewStyle().
			Background(ColorPurpleDim).
			Foreground(ColorBright).
			Bold(true).
			Padding(0, 1)

	styleBarInfo = lipgloss.NewStyle().
			Background(ColorSurface).
			Foreground(ColorSecondary).
			Padding(0, 1)

	styleBarHints = lipgloss.NewStyle().
			Background(ColorSurface).
			Foreground(ColorDim)

	styleBarMsgSuccess = lipgloss.NewStyle().
				Background(ColorSurface).
				Foreground(ColorGreen).
				Bold(true)

	styleBarMsgError = lipgloss.NewStyle().
				Background(ColorSurface).
				Foreground(ColorRed).
				Bold(true)

	styleBarMsgWarning = lipgloss.NewStyle().
				Background(ColorSurface).
				Foreground(ColorAmber).
				Bold(true)

	styleBarMsgInfo = lipgloss.NewStyle().
			Background(ColorSurface).
			Foreground(ColorPrimary)
)

func (m StatusBarModel) View() string {
	if m.width <= 0 {
		return ""
	}

	// Left: mode badge.
	modeBadge := styleBarMode.Render(m.mode)

	// Info segment: resource, prop count, filter count.
	var infoParts []string
	if m.resource != "" {
		infoParts = append(infoParts, m.resource)
	}
	if m.propCnt > 0 {
		infoParts = append(infoParts, fmt.Sprintf("%d props", m.propCnt))
	}
	if m.filterCnt > 0 {
		infoParts = append(infoParts, fmt.Sprintf("%d filters", m.filterCnt))
	}
	info := ""
	if len(infoParts) > 0 {
		info = styleBarInfo.Render(strings.Join(infoParts, "  "))
	}

	// Center: transient message OR keyboard hints.
	var center string
	if m.message != "" {
		var msgStyle lipgloss.Style
		switch m.messageLevel {
		case "success":
			msgStyle = styleBarMsgSuccess
		case "error":
			msgStyle = styleBarMsgError
		case "warning":
			msgStyle = styleBarMsgWarning
		default:
			msgStyle = styleBarMsgInfo
		}
		center = msgStyle.Render(" " + m.message + " ")
	} else {
		hints := m.hints
		if hints == "" {
			hints = "? Help"
		}
		center = styleBarHints.Render(hints)
	}

	// Compose: modeBadge | info + (gap) + center
	pipe := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSurface).Render(" \u2502 ")
	leftContent := modeBadge
	if info != "" {
		leftContent += pipe + info
	}

	leftLen := lipgloss.Width(leftContent)
	centerLen := lipgloss.Width(center)

	// Fill the bar to full width with surface background.
	remaining := m.width - leftLen - centerLen
	if remaining < 1 {
		// Not enough room -- compact layout.
		bar := leftContent + " " + center
		return lipgloss.NewStyle().Background(ColorSurface).Width(m.width).Render(bar)
	}

	gap := lipgloss.NewStyle().Background(ColorSurface).Width(remaining).Render("")
	bar := leftContent + gap + center

	return lipgloss.NewStyle().Background(ColorSurface).Width(m.width).Render(bar)
}

func (m StatusBarModel) renderAuth() string {
	switch m.authState {
	case AuthConnected:
		user := m.authUser
		if user == "" {
			user = "Connected"
		}
		return lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorBg).Render("● " + user)
	case AuthConnecting:
		return lipgloss.NewStyle().Foreground(ColorAmber).Background(ColorBg).Render("Authenticating...")
	default:
		return lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("Not connected")
	}
}

// --- Setters ---

func (m *StatusBarModel) SetWidth(w int)           { m.width = w }
func (m *StatusBarModel) SetMode(mode string)      { m.mode = mode }
func (m *StatusBarModel) SetResource(r string)     { m.resource = r }
func (m *StatusBarModel) SetPropCount(n int)        { m.propCnt = n }
func (m *StatusBarModel) SetFilterCount(n int)      { m.filterCnt = n }
func (m *StatusBarModel) SetAuthState(a AuthState)  { m.authState = a }
func (m *StatusBarModel) SetAuthUser(u string)      { m.authUser = u }
func (m *StatusBarModel) SetAIState(s AIState)      { m.aiState = s }
func (m *StatusBarModel) SetMessage(text, level string) {
	m.message = text
	m.messageLevel = level
}
func (m *StatusBarModel) ClearMessage() {
	m.message = ""
	m.messageLevel = ""
}
func (m *StatusBarModel) SetHints(h string) { m.hints = h }

package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// SidebarWidth is the fixed width of the sidebar pane.
const SidebarWidth = 32

const (
	sidebarHeaderHeight = 5
	sidebarFooterHeight = 3
)

// Sidebar menu item indices.
const (
	SidebarQuery     = 0
	SidebarLibrary   = 1
	SidebarAI        = 2
	SidebarWorkspace = 3
	SidebarHistory   = 4
)

type sidebarMenuItem struct {
	key      string
	label    string
	disabled bool
}

var sidebarMenuItems = []sidebarMenuItem{
	{key: "Q", label: "Query Builder"},
	{key: "L", label: "Query Library"},
	{key: "A", label: "AI Query", disabled: true},
	{key: "W", label: "Workspaces"},
	{key: "H", label: "History"},
}

// SidebarModel is the persistent left-side navigation panel.
type SidebarModel struct {
	activeMode int // maps to SidebarQuery/Library/Workspace
	focused    bool
	width      int
	height     int
	version    string
	authUser   string
}

// NewSidebar creates a SidebarModel with defaults.
func NewSidebar() SidebarModel {
	return SidebarModel{
		activeMode: SidebarQuery,
		width:      SidebarWidth,
	}
}

// SubContentHeight returns the available height for sub-content within the sidebar.
// Callers use this to size the sub-content models before rendering.
func (m SidebarModel) SubContentHeight() int {
	overhead := sidebarHeaderHeight + len(sidebarMenuItems) + sidebarFooterHeight
	h := m.height - overhead
	if h < 1 {
		h = 1
	}
	return h
}

// View renders the sidebar. subContent is the rendered string for the
// expanded section under the active menu item (from Navigator, Library, or Workspace).
func (m SidebarModel) View(subContent string) string {
	contentWidth := m.width - 2
	if contentWidth < 1 {
		contentWidth = 1
	}

	// bgLine pads a line with background-colored spaces to fill the sidebar width.
	pad := lipgloss.NewStyle().Background(ColorSidebarBg)
	bgLine := func(s string) string {
		w := lipgloss.Width(s)
		if w < contentWidth {
			s += pad.Render(strings.Repeat(" ", contentWidth-w))
		}
		return s
	}
	sp := lipgloss.NewStyle().Background(ColorSidebarBg).Render(" ")

	var lines []string

	// Brand block uses the full header area instead of a single compact line.
	lines = append(lines, m.renderBrandBlock(contentWidth)...)

	// Header divider.
	lines = append(lines, StyleSidebarSeparator.Render(strings.Repeat("\u2500", contentWidth)))
	lines = append(lines, bgLine(""))

	// Render menu items with sub-content under the active one.
	dimBracket := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg)
	accentStyle := lipgloss.NewStyle().Foreground(ColorPurple).Background(ColorSidebarBg)
	for i, item := range sidebarMenuItems {
		modeIdx := menuIdxToMode(i)

		// Active indicator: left accent bar or space.
		var accent string
		if modeIdx == m.activeMode {
			accent = accentStyle.Render("\u258E")
		} else {
			accent = pad.Render(" ")
		}

		// Shortcut badge: dim brackets, styled key letter.
		bracketL := dimBracket.Render("[")
		bracketR := dimBracket.Render("]")

		if item.disabled {
			keyLetter := dimBracket.Render(item.key)
			shortcut := bracketL + keyLetter + bracketR
			label := StyleSidebarMenuItem.Render(item.label)
			suffix := lipgloss.NewStyle().Foreground(ColorAmber).Background(ColorSidebarBg).Italic(true).Render(" coming soon")
			lines = append(lines, bgLine(accent+shortcut+sp+label+suffix))
			continue
		}

		keyLetter := StyleSidebarKey.Render(item.key)
		shortcut := bracketL + keyLetter + bracketR

		var label string
		if modeIdx == m.activeMode {
			label = StyleSidebarMenuActive.Render(item.label)
		} else {
			label = StyleSidebarMenuItem.Render(item.label)
		}
		lines = append(lines, bgLine(accent+shortcut+sp+label))

		// Insert sub-content below the active menu item.
		if modeIdx == m.activeMode && subContent != "" {
			lines = append(lines, subContent)
		}
	}

	// Footer: separator + auth status at bottom.
	content := strings.Join(lines, "\n")
	contentLines := strings.Count(content, "\n") + 1
	innerHeight := m.height
	if innerHeight < 1 {
		innerHeight = 1
	}

	// Pad blank lines, then footer separator + auth + meta.
	footerSep := lipgloss.NewStyle().Foreground(ColorBorder).Background(ColorSidebarBg).
		Render(strings.Repeat("\u2500", contentWidth))
	authLine := bgLine(m.renderAuth())
	metaLine := bgLine(m.renderFooterMeta())
	padLines := innerHeight - contentLines - 3 // -3 for separator + auth + meta
	if padLines > 0 {
		blankLine := bgLine("")
		for j := 0; j < padLines; j++ {
			content += "\n" + blankLine
		}
	}
	content += "\n" + footerSep
	content += "\n" + authLine
	content += "\n" + metaLine

	borderStyle := StyleInactiveBorder.Background(ColorSidebarBg)
	if m.focused {
		borderStyle = StyleFocusBorder.Background(ColorSidebarBg)
	}

	return borderStyle.
		Width(m.width).
		Height(innerHeight).
		Render(content)
}

func (m SidebarModel) renderBrandBlock(contentWidth int) []string {
	centered := lipgloss.NewStyle().
		Width(contentWidth).
		Align(lipgloss.Center).
		Background(ColorSidebarBg)

	brand := lipgloss.JoinHorizontal(
		lipgloss.Center,
		lipgloss.NewStyle().
			Foreground(ColorPurpleBright).
			Background(ColorSidebarBg).
			Bold(true).
			Render("Intune"),
		lipgloss.NewStyle().
			Foreground(ColorBright).
			Background(ColorSidebarBg).
			Bold(true).
			Render("QL"),
	)

	panelWidth := lipgloss.Width("IntuneQL") + 8
	if panelWidth > contentWidth {
		panelWidth = contentWidth
	}

	panel := lipgloss.NewStyle().
		Width(panelWidth).
		Align(lipgloss.Center).
		Background(ColorPurpleBg).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(ColorPurple).
		Padding(0, 2).
		Render(brand)

	lines := []string{}
	for _, line := range strings.Split(panel, "\n") {
		lines = append(lines, centered.Render(line))
	}
	return lines
}

func (m SidebarModel) renderAuth() string {
	sp := lipgloss.NewStyle().Background(ColorSidebarBg).Render(" ")
	if m.authUser != "" {
		dot := lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorSidebarBg).Render("●")
		user := lipgloss.NewStyle().Foreground(ColorSecondary).Background(ColorSidebarBg).Render(m.authUser)
		return dot + sp + user
	}
	return StyleSidebarAuth.Render("Not connected")
}

func (m SidebarModel) renderFooterMeta() string {
	version := m.version
	if version == "" {
		version = "0.1"
	}
	if !strings.HasPrefix(strings.ToLower(version), "v") {
		version = "v" + version
	}

	dim := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg)
	amber := lipgloss.NewStyle().Foreground(ColorAmber).Background(ColorSidebarBg)

	return dim.Render(version+" ") + amber.Render("Preview") + dim.Render(" | ? Feedback")
}

// menuIdxToMode converts a menu item index to the activeMode value,
// skipping the disabled AI item.
func menuIdxToMode(menuIdx int) int {
	switch menuIdx {
	case 0:
		return SidebarQuery
	case 1:
		return SidebarLibrary
	case 3:
		return SidebarWorkspace
	case 4:
		return SidebarHistory
	default:
		return -1 // disabled
	}
}

// --- Setters ---

func (m *SidebarModel) SetFocused(f bool)      { m.focused = f }
func (m *SidebarModel) SetSize(w, h int)       { m.width = w; m.height = h }
func (m *SidebarModel) SetActiveMode(mode int) { m.activeMode = mode }
func (m *SidebarModel) SetVersion(v string)    { m.version = v }
func (m *SidebarModel) SetAuthUser(u string)   { m.authUser = u }
func (m SidebarModel) IsFocused() bool         { return m.focused }

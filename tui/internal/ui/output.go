package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/atotto/clipboard"
	"github.com/ugurkocde/IntuneQL/internal/query"
	"github.com/ugurkocde/IntuneQL/internal/schema"
)

// OutputCopiedMsg is sent when a URL or snippet is copied from the output pane.
type OutputCopiedMsg struct {
	Text string
}

// OutputWidth is the fixed width of the output/info pane.
const OutputWidth = 38

// OutputModel is the right pane showing URL preview, schema info, and permissions.
type OutputModel struct {
	resource  *schema.Resource
	state     query.State
	focused   bool
	width     int
	height    int
	scrollOff int
}

// NewOutput creates a new OutputModel.
func NewOutput() OutputModel {
	return OutputModel{
		width: OutputWidth,
	}
}

func (m OutputModel) Init() tea.Cmd { return nil }

func (m OutputModel) Update(msg tea.Msg) (OutputModel, tea.Cmd) {
	if !m.focused {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "k":
			if m.scrollOff > 0 {
				m.scrollOff--
			}
		case "down", "j":
			m.scrollOff++
		case "c":
			// Copy raw URL to clipboard.
			if m.state.Resource != "" {
				url := m.state.BuildURL()
				_ = clipboard.WriteAll(url)
				return m, func() tea.Msg { return OutputCopiedMsg{Text: "URL copied to clipboard"} }
			}
		case "p":
			// Copy as PowerShell snippet.
			if m.state.Resource != "" {
				err := query.ExportPowerShell(m.state)
				if err != nil {
					return m, func() tea.Msg { return OutputCopiedMsg{Text: "Copy failed: " + err.Error()} }
				}
				return m, func() tea.Msg { return OutputCopiedMsg{Text: "PowerShell snippet copied"} }
			}
		}
	}

	return m, nil
}

func (m OutputModel) View() string {
	contentWidth := m.width - 2
	dividerLine := lipgloss.NewStyle().Foreground(ColorBorder).Background(ColorBg).Render(
		strings.Repeat("\u2500", contentWidth))

	var sections []string

	// URL preview.
	sections = append(sections, StyleSectionLabel.Render("URL Preview"))
	if m.state.Resource == "" {
		sections = append(sections, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("(no resource selected)"))
	} else {
		url := m.state.BuildURL()
		sections = append(sections, renderColoredURL(url, contentWidth)...)

		// Show method.
		if m.resource != nil && m.resource.IsPostReport {
			sections = append(sections, lipgloss.NewStyle().Foreground(ColorAmber).Background(ColorBg).Bold(true).Render("POST"))
			sections = append(sections, dividerLine)
			sections = append(sections, StyleSectionLabel.Render("Request Body"))
			body := m.state.BuildPostBody()
			for _, line := range strings.Split(body, "\n") {
				sections = append(sections, lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(
					truncate(line, contentWidth),
				))
			}
		} else {
			sections = append(sections, lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorBg).Bold(true).Render("GET"))
		}
	}

	sections = append(sections, dividerLine)

	// Permissions.
	if m.resource != nil {
		sections = append(sections, StyleSectionLabel.Render("Permissions"))
		for _, p := range m.resource.Permissions {
			sections = append(sections, lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorBg).Render("  + "+p))
		}
		if len(m.resource.WritePermissions) > 0 {
			sections = append(sections, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("  Write:"))
			for _, p := range m.resource.WritePermissions {
				sections = append(sections, lipgloss.NewStyle().Foreground(ColorAmber).Background(ColorBg).Render("    "+p))
			}
		}
		sections = append(sections, dividerLine)
	}

	// Schema info: property types and descriptions.
	if m.resource != nil && len(m.state.SelectedProps) > 0 {
		sections = append(sections, StyleSectionLabel.Render("Selected Properties"))
		for _, sp := range m.state.SelectedProps {
			for _, p := range m.resource.Properties {
				if p.Name == sp {
					bg := lipgloss.NewStyle().Background(ColorBg)
					name := lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(p.Name)
					ptype := lipgloss.NewStyle().Foreground(ColorBlue).Background(ColorBg).Render(p.Type)
					sections = append(sections, bg.Render("  ")+name+bg.Render(" (")+ptype+bg.Render(")"))
					if p.Description != "" {
						desc := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("  " + p.Description)
						sections = append(sections, truncate(desc, contentWidth))
					}
					if len(p.EnumValues) > 0 {
						enumStr := strings.Join(p.EnumValues, ", ")
						sections = append(sections, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render(
							truncate("  Enum: "+enumStr, contentWidth),
						))
					}
					break
				}
			}
		}
	}

	// Action hints when focused.
	if m.focused && m.state.Resource != "" {
		sections = append(sections, lipgloss.NewStyle().Foreground(ColorBorder).Background(ColorBg).Render(
			strings.Repeat("\u2500", contentWidth)))
		sections = append(sections, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render(
			"c Copy URL  p PowerShell  j/k Scroll"))
	}

	// Apply scroll offset.
	allLines := strings.Split(strings.Join(sections, "\n"), "\n")
	maxVisible := m.height - 2
	if maxVisible < 1 {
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
	visibleLines := allLines[m.scrollOff:endIdx]
	content := strings.Join(visibleLines, "\n")

	borderStyle := StyleInactiveBorder
	if m.focused {
		borderStyle = StyleFocusBorder
	}

	return borderStyle.
		Width(m.width).
		Height(m.height).
		Render(fillBg(content, contentWidth))
}

// --- Setters ---

// SetResource updates the displayed resource.
func (m *OutputModel) SetResource(r *schema.Resource) {
	m.resource = r
	m.scrollOff = 0
}

// SetState updates the query state for URL preview.
func (m *OutputModel) SetState(s query.State) {
	m.state = s
}

// SetFocused sets keyboard focus.
func (m *OutputModel) SetFocused(f bool) { m.focused = f }

// SetSize sets the pane dimensions.
func (m *OutputModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

// renderColoredURL splits a Graph API URL into syntax-colored segments and
// wraps them to fit within maxWidth.
func renderColoredURL(url string, maxWidth int) []string {
	dimStyle := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg)
	secStyle := lipgloss.NewStyle().Foreground(ColorSecondary).Background(ColorBg)
	pathStyle := lipgloss.NewStyle().Foreground(ColorCyan).Background(ColorBg)
	keyStyle := lipgloss.NewStyle().Foreground(ColorPurple).Background(ColorBg)
	valStyle := lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorBg)

	// Split at ? to separate base from query string.
	parts := strings.SplitN(url, "?", 2)
	basePart := parts[0]
	queryPart := ""
	if len(parts) > 1 {
		queryPart = parts[1]
	}

	var lines []string

	// Color the base URL.
	// e.g., https://graph.microsoft.com/v1.0/deviceManagement/managedDevices
	var colored string
	if idx := strings.Index(basePart, ".com/"); idx >= 0 {
		host := basePart[:idx+4] // up to ".com"
		rest := basePart[idx+4:]
		// Find version segment like /v1.0/ or /beta/
		if len(rest) > 1 {
			nextSlash := strings.Index(rest[1:], "/")
			if nextSlash >= 0 {
				version := rest[:nextSlash+2]
				path := rest[nextSlash+2:]
				colored = dimStyle.Render(host) + secStyle.Render(version) + pathStyle.Render(path)
			} else {
				colored = dimStyle.Render(host) + pathStyle.Render(rest)
			}
		} else {
			colored = dimStyle.Render(basePart)
		}
	} else {
		colored = pathStyle.Render(basePart)
	}

	// Wrap the base URL if needed.
	plainBase := basePart
	if len(plainBase) > maxWidth {
		// Just render as wrapped plain colored lines.
		for len(basePart) > maxWidth {
			lines = append(lines, StyleURL.Render(basePart[:maxWidth]))
			basePart = basePart[maxWidth:]
		}
		if basePart != "" {
			lines = append(lines, StyleURL.Render(basePart))
		}
	} else {
		lines = append(lines, colored)
	}

	// Color query parameters.
	if queryPart != "" {
		params := strings.Split(queryPart, "&")
		for _, param := range params {
			kv := strings.SplitN(param, "=", 2)
			key := kv[0]
			val := ""
			if len(kv) > 1 {
				val = kv[1]
			}

			var paramLine string
			if strings.HasPrefix(key, "$filter") {
				paramLine = keyStyle.Render("$filter=") + colorFilterExpr(val)
			} else if strings.HasPrefix(key, "$select") {
				paramLine = keyStyle.Render("$select=") + valStyle.Render(val)
			} else if strings.HasPrefix(key, "$") {
				paramLine = keyStyle.Render(key+"=") + valStyle.Render(val)
			} else {
				paramLine = dimStyle.Render(key + "=" + val)
			}

			// Wrap long parameter lines.
			plainParam := param
			if len(plainParam) > maxWidth {
				for len(plainParam) > maxWidth {
					lines = append(lines, StyleURL.Render(plainParam[:maxWidth]))
					plainParam = plainParam[maxWidth:]
				}
				if plainParam != "" {
					lines = append(lines, StyleURL.Render(plainParam))
				}
			} else {
				lines = append(lines, paramLine)
			}
		}
	}

	return lines
}

// colorFilterExpr highlights OData operators and logical connectors within a
// $filter expression value. Comparison operators (eq, ne, gt, lt, ge, le) and
// functions (startsWith, contains, endsWith) are rendered in amber; logical
// connectors (and, or, not) are rendered in purple to distinguish them.
func colorFilterExpr(expr string) string {
	filterStyle := lipgloss.NewStyle().Foreground(ColorOrange).Background(ColorBg)
	opStyle := lipgloss.NewStyle().Foreground(ColorAmber).Background(ColorBg).Bold(true)
	logicStyle := lipgloss.NewStyle().Foreground(ColorPurpleBright).Background(ColorBg).Bold(true)

	// OData comparison operators -- matched as whole words only.
	compOps := []string{"eq", "ne", "gt", "lt", "ge", "le"}
	// Logical connectors.
	logicOps := []string{"and", "or", "not"}
	// OData functions -- matched as prefix before '('.
	funcOps := []string{"startsWith", "contains", "endsWith"}

	tokens := strings.Fields(expr)
	var parts []string
	for _, tok := range tokens {
		styled := false

		// Check logical connectors first (higher visual priority).
		for _, lo := range logicOps {
			if tok == lo {
				parts = append(parts, logicStyle.Render(tok))
				styled = true
				break
			}
		}
		if styled {
			continue
		}

		// Check comparison operators.
		for _, co := range compOps {
			if tok == co {
				parts = append(parts, opStyle.Render(tok))
				styled = true
				break
			}
		}
		if styled {
			continue
		}

		// Check function calls (e.g., "contains(displayName,'foo')").
		for _, fo := range funcOps {
			if strings.HasPrefix(tok, fo+"(") {
				parts = append(parts, opStyle.Render(fo)+filterStyle.Render(tok[len(fo):]))
				styled = true
				break
			}
		}
		if styled {
			continue
		}

		parts = append(parts, filterStyle.Render(tok))
	}

	return strings.Join(parts, filterStyle.Render(" "))
}

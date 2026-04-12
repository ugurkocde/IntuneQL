package ui

import (
	"image/color"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/ugurkocde/IntuneQL/internal/schema"
)

// NavigatorWidth is the fixed width of the navigator pane.
const NavigatorWidth = 32

// ResourceSelectedMsg is sent when the user selects a resource in the navigator.
type ResourceSelectedMsg struct {
	Resource *schema.Resource
}

// categoryOrder defines the display order for resource categories.
var categoryOrder = []string{
	"Devices",
	"Compliance",
	"Configuration",
	"Policies",
	"Scripts",
	"Apps",
	"Enrollment",
	"Autopilot",
	"Windows Updates",
	"RBAC",
	"Partners",
	"Notifications",
	"Security",
	"Reporting",
	"Troubleshooting",
	"Tunnel",
	"Cloud PC",
	"Audit",
}

type navNode struct {
	category  string
	resources []*schema.Resource
	expanded  bool
}

// NavigatorModel is the left pane resource tree.
type NavigatorModel struct {
	schema    *schema.Schema
	nodes     []navNode
	cursor    int  // flat cursor index across all visible rows
	focused   bool
	width     int
	height    int
	filter    string
	filtering bool
	flatRows  []navRow // computed from nodes, cached for rendering
}

type navRowKind int

const (
	navRowCategory navRowKind = iota
	navRowResource
)

type navRow struct {
	kind     navRowKind
	label    string
	nodeIdx  int
	resIdx   int
	resource *schema.Resource
}

// NewNavigator creates a NavigatorModel from a loaded schema.
func NewNavigator(s *schema.Schema) NavigatorModel {
	m := NavigatorModel{
		schema: s,
		width:  NavigatorWidth,
	}
	m.buildNodes()
	m.rebuildFlatRows()
	return m
}

func (m *NavigatorModel) buildNodes() {
	byCategory := m.schema.ResourcesByCategory()

	// Use the ordered category list, then append any categories
	// present in the schema but not in the predefined order.
	seen := make(map[string]bool)
	m.nodes = nil

	for _, cat := range categoryOrder {
		if resources, ok := byCategory[cat]; ok {
			sort.Slice(resources, func(i, j int) bool {
				return resources[i].DisplayName < resources[j].DisplayName
			})
			m.nodes = append(m.nodes, navNode{
				category:  cat,
				resources: resources,
				expanded:  false,
			})
			seen[cat] = true
		}
	}

	// Any remaining categories not in the predefined order.
	var extra []string
	for cat := range byCategory {
		if !seen[cat] {
			extra = append(extra, cat)
		}
	}
	sort.Strings(extra)
	for _, cat := range extra {
		resources := byCategory[cat]
		sort.Slice(resources, func(i, j int) bool {
			return resources[i].DisplayName < resources[j].DisplayName
		})
		m.nodes = append(m.nodes, navNode{
			category:  cat,
			resources: resources,
			expanded:  false,
		})
	}
}

func (m *NavigatorModel) rebuildFlatRows() {
	m.flatRows = nil
	for ni, node := range m.nodes {
		// Apply filter to category visibility.
		if m.filter != "" {
			hasMatch := false
			for _, r := range node.resources {
				if strings.Contains(strings.ToLower(r.DisplayName), strings.ToLower(m.filter)) {
					hasMatch = true
					break
				}
			}
			if !hasMatch && !strings.Contains(strings.ToLower(node.category), strings.ToLower(m.filter)) {
				continue
			}
		}

		m.flatRows = append(m.flatRows, navRow{
			kind:    navRowCategory,
			label:   node.category,
			nodeIdx: ni,
		})

		if node.expanded {
			for ri, r := range node.resources {
				if m.filter != "" && !strings.Contains(strings.ToLower(r.DisplayName), strings.ToLower(m.filter)) {
					continue
				}
				m.flatRows = append(m.flatRows, navRow{
					kind:     navRowResource,
					label:    r.DisplayName,
					nodeIdx:  ni,
					resIdx:   ri,
					resource: r,
				})
			}
		}
	}
}

func (m NavigatorModel) Init() tea.Cmd { return nil }

func (m NavigatorModel) Update(msg tea.Msg) (NavigatorModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if !m.focused {
			return m, nil
		}

		// When filtering is active, capture typed characters before the
		// normal key handler so navigation keys don't interfere.
		if m.filtering {
			switch msg.String() {
			case "esc":
				m.filtering = false
				m.filter = ""
				m.rebuildFlatRows()
				return m, nil
			case "backspace":
				if len(m.filter) > 0 {
					m.filter = m.filter[:len(m.filter)-1]
					m.rebuildFlatRows()
				}
				return m, nil
			case "enter":
				m.filtering = false
				return m, nil
			default:
				if len(msg.String()) == 1 {
					m.filter += msg.String()
					m.rebuildFlatRows()
					if m.cursor >= len(m.flatRows) && len(m.flatRows) > 0 {
						m.cursor = len(m.flatRows) - 1
					}
				}
				return m, nil
			}
		}

		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.flatRows)-1 {
				m.cursor++
			}
		case "enter", " ":
			if m.cursor < len(m.flatRows) {
				row := m.flatRows[m.cursor]
				switch row.kind {
				case navRowCategory:
					m.nodes[row.nodeIdx].expanded = !m.nodes[row.nodeIdx].expanded
					m.rebuildFlatRows()
					// Keep cursor in bounds after rebuild.
					if m.cursor >= len(m.flatRows) {
						m.cursor = len(m.flatRows) - 1
					}
				case navRowResource:
					return m, func() tea.Msg {
						return ResourceSelectedMsg{Resource: row.resource}
					}
				}
			}
		case "/":
			// TODO: integrate with cmdline for search
			m.filtering = !m.filtering
			if !m.filtering {
				m.filter = ""
				m.rebuildFlatRows()
			}
		case "esc":
			if m.filtering {
				m.filtering = false
				m.filter = ""
				m.rebuildFlatRows()
			}
		}
	}
	return m, nil
}

// ViewContent renders the navigator's inner content (title + categories + resources)
// without a border. The contentWidth and maxHeight parameters control sizing.
func (m NavigatorModel) ViewContent(contentWidth, maxHeight int) string {
	var lines []string

	pad := lipgloss.NewStyle().Background(ColorSidebarBg)

	bgLine := func(s string) string {
		w := lipgloss.Width(s)
		if w < contentWidth {
			s += pad.Render(strings.Repeat(" ", contentWidth-w))
		}
		return s
	}

	title := lipgloss.NewStyle().Foreground(ColorPurple).Background(ColorSidebarBg).Bold(true).Render("Resources")
	lines = append(lines, bgLine(title))

	if m.filtering || m.filter != "" {
		filterIndicator := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg).Render("/ ") +
			lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorSidebarBg).Render(m.filter)
		lines = append(lines, bgLine(filterIndicator))
	} else {
		lines = append(lines, bgLine(""))
	}

	// Determine visible range for scrolling, reserving lines for hint rows.
	maxVisible := maxHeight - 2 // account for title + blank line
	if maxVisible < 1 {
		maxVisible = 10
	}

	startIdx := 0
	if m.cursor >= maxVisible {
		startIdx = m.cursor - maxVisible + 1
	}

	// Reserve space for "more above/below" hint lines.
	showAbove := startIdx > 0
	if showAbove {
		maxVisible--
		startIdx = m.cursor - maxVisible + 1
		if startIdx < 1 {
			startIdx = 1
		}
	}
	endIdx := startIdx + maxVisible
	if endIdx > len(m.flatRows) {
		endIdx = len(m.flatRows)
	}
	showBelow := endIdx < len(m.flatRows)
	if showBelow && endIdx-startIdx >= maxVisible {
		maxVisible--
		endIdx = startIdx + maxVisible
		if endIdx > len(m.flatRows) {
			endIdx = len(m.flatRows)
		}
	}

	if showAbove {
		hint := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg).Width(contentWidth).Render("  ... more above")
		lines = append(lines, hint)
	}

	for i := startIdx; i < endIdx; i++ {
		row := m.flatRows[i]
		isCursor := i == m.cursor
		// Fade boundary rows to hint at more content beyond.
		fade := !isCursor && ((i == startIdx && startIdx > 0) || (i == endIdx-1 && endIdx < len(m.flatRows)))

		var line string
		switch row.kind {
		case navRowCategory:
			expanded := m.nodes[row.nodeIdx].expanded
			arrow := "\u25B8" // small right-pointing triangle
			if expanded {
				arrow = "\u25BE" // small down-pointing triangle
			}
			count := len(m.nodes[row.nodeIdx].resources)
			if isCursor && m.focused {
				plainLabel := arrow + " " + row.label + " (" + itoa(count) + ")"
				line = StyleSelected.Width(contentWidth).Render(truncate(plainLabel, contentWidth))
			} else {
				// Arrow color: purple when expanded, dim when collapsed.
				arrowColor := ColorDim
				if expanded {
					arrowColor = ColorPurple
				}
				styledArrow := lipgloss.NewStyle().Foreground(arrowColor).Background(ColorSidebarBg).Render(arrow)
				catLabel := lipgloss.NewStyle().Foreground(ColorYellow).Background(ColorSidebarBg).Render(" " + row.label)
				countLabel := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg).Render(
					" (" + itoa(count) + ")",
				)
				combined := styledArrow + catLabel + countLabel
				w := lipgloss.Width(combined)
				if w < contentWidth {
					combined += lipgloss.NewStyle().Background(ColorSidebarBg).Render(strings.Repeat(" ", contentWidth-w))
				}
				line = combined
			}
		case navRowResource:
			// Determine tree-line prefix.
			isLast := m.isLastResourceInCategory(i)
			prefix := "\u251C " // tee
			if isLast {
				prefix = "\u2514 " // corner
			}
			prefixWidth := lipgloss.Width(prefix)
			nameMaxWidth := contentWidth - prefixWidth
			if nameMaxWidth < 5 {
				nameMaxWidth = 5
			}
			if isCursor && m.focused {
				line = StyleSelected.Width(contentWidth).Render(truncate(prefix+row.label, contentWidth))
			} else {
				treeLine := lipgloss.NewStyle().Foreground(ColorBorder).Background(ColorSidebarBg).Render(prefix)
				truncName := truncate(row.label, nameMaxWidth)
				name := lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorSidebarBg).Render(truncName)
				resLabel := treeLine + name
				w := lipgloss.Width(resLabel)
				if w < contentWidth {
					resLabel += lipgloss.NewStyle().Background(ColorSidebarBg).Render(strings.Repeat(" ", contentWidth-w))
				}
				line = resLabel
			}
		}
		// Apply fade to boundary rows.
		if fade {
			var plain string
			switch row.kind {
			case navRowCategory:
				arrow := "\u25B8"
				if m.nodes[row.nodeIdx].expanded {
					arrow = "\u25BE"
				}
				plain = arrow + " " + row.label + " (" + itoa(len(m.nodes[row.nodeIdx].resources)) + ")"
			case navRowResource:
				prefix := "\u251C "
				if m.isLastResourceInCategory(i) {
					prefix = "\u2514 "
				}
				plain = prefix + row.label
			}
			line = lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg).Width(contentWidth).
				Render(truncate(plain, contentWidth))
		}
		lines = append(lines, line)
	}

	if endIdx < len(m.flatRows) {
		hint := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg).Width(contentWidth).Render("  ... more below")
		lines = append(lines, hint)
	}

	return strings.Join(lines, "\n")
}

func (m NavigatorModel) View() string {
	contentWidth := m.width - 2
	maxHeight := m.height

	content := m.ViewContent(contentWidth, maxHeight)

	borderStyle := StyleInactiveBorder.Background(ColorSidebarBg)
	if m.focused {
		borderStyle = StyleFocusBorder.Background(ColorSidebarBg)
	}

	return borderStyle.
		Width(m.width).
		Height(m.height).
		Render(fillBgWith(content, contentWidth, ColorSidebarBg))
}

// isLastResourceInCategory checks if the flat row at index i is the last
// resource item in its expanded category.
func (m NavigatorModel) isLastResourceInCategory(idx int) bool {
	if idx >= len(m.flatRows) {
		return true
	}
	// Check if next row is not a resource in the same category.
	if idx+1 >= len(m.flatRows) {
		return true
	}
	next := m.flatRows[idx+1]
	return next.kind != navRowResource || next.nodeIdx != m.flatRows[idx].nodeIdx
}

// SetFocused sets whether this pane has keyboard focus.
func (m *NavigatorModel) SetFocused(f bool) { m.focused = f }

// SetSize sets the available height.
func (m *NavigatorModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

// SetFilter sets the filter string and rebuilds the flat rows.
func (m *NavigatorModel) SetFilter(f string) {
	m.filter = f
	m.rebuildFlatRows()
	if m.cursor >= len(m.flatRows) && len(m.flatRows) > 0 {
		m.cursor = len(m.flatRows) - 1
	}
}

// --- helpers ---

// fillBg pads each line of content with background-colored spaces to the
// given width so no terminal background leaks through. Uses explicit padding
// instead of style wrapping to avoid ANSI nesting issues.
func fillBg(content string, width int) string {
	return fillBgWith(content, width, ColorBg)
}

// fillBgWith pads each line with the specified background color.
func fillBgWith(content string, width int, bg color.Color) string {
	pad := lipgloss.NewStyle().Background(bg)
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		w := lipgloss.Width(line)
		if w < width {
			line += pad.Render(strings.Repeat(" ", width-w))
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

// bgSp returns a single space with the standard dark background.
func bgSp() string {
	return lipgloss.NewStyle().Background(ColorBg).Render(" ")
}

func truncate(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= maxWidth {
		return s
	}
	// Truncate rune-by-rune checking visual width at each step.
	result := ""
	for _, r := range s {
		candidate := result + string(r)
		if lipgloss.Width(candidate) > maxWidth-1 {
			return result + "~"
		}
		result = candidate
	}
	return result + "~"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}

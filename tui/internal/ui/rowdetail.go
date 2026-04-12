package ui

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// RowDetailMsg is sent when the user presses Enter on a results row.
type RowDetailMsg struct {
	Row   map[string]interface{}
	Props []string
}

// RowDetailCloseMsg is sent when the user closes the row detail modal.
type RowDetailCloseMsg struct{}

// RowDetailModel is the scrollable row detail modal overlay.
type RowDetailModel struct {
	active    bool
	width     int
	height    int
	data      map[string]interface{}
	props     []string // ordered property names
	scrollOff int
	lineCount int // total rendered lines, set by View for scroll clamping
}

// NewRowDetail creates a new RowDetailModel.
func NewRowDetail() RowDetailModel {
	return RowDetailModel{}
}

func (m RowDetailModel) Init() tea.Cmd { return nil }

func (m RowDetailModel) Update(msg tea.Msg) (RowDetailModel, tea.Cmd) {
	if !m.active {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc", "q":
			m.active = false
			m.scrollOff = 0
			return m, func() tea.Msg { return RowDetailCloseMsg{} }
		case "up", "k":
			if m.scrollOff > 0 {
				m.scrollOff--
			}
		case "down", "j":
			maxVisible := m.height - 6
			if maxVisible < 10 {
				maxVisible = 10
			}
			maxScroll := m.lineCount - maxVisible
			if maxScroll < 0 {
				maxScroll = 0
			}
			if m.scrollOff < maxScroll {
				m.scrollOff++
			}
		}
	}
	return m, nil
}

func (m *RowDetailModel) View() string {
	if !m.active || m.data == nil {
		return ""
	}

	modalW := m.width * 4 / 5
	if modalW > 100 {
		modalW = 100
	}
	if modalW < 40 {
		modalW = 40
	}
	contentW := modalW - 6 // padding + border

	// Header: identify the row by displayName, then id, then first string value.
	header := rowIdentifier(m.data)
	headerLine := lipgloss.NewStyle().
		Foreground(ColorYellow).
		Background(ColorSurface).
		Bold(true).
		Width(contentW).
		Render(header)

	separator := lipgloss.NewStyle().
		Foreground(ColorBorder).
		Background(ColorSurface).
		Width(contentW).
		Render(strings.Repeat("\u2500", contentW))

	// Build property lines.
	props := m.props
	if len(props) == 0 {
		props = sortedKeys(m.data)
	}

	keyW := longestKey(props)
	if keyW > 30 {
		keyW = 30
	}
	valW := contentW - keyW - 3 // " : " separator
	if valW < 20 {
		valW = 20
	}

	var allLines []string
	allLines = append(allLines, headerLine)
	allLines = append(allLines, separator)

	for _, prop := range props {
		val, ok := m.data[prop]
		if !ok {
			continue
		}
		keyStr := lipgloss.NewStyle().
			Foreground(ColorPurpleBright).
			Background(ColorSurface).
			Bold(true).
			Width(keyW).
			Render(truncate(prop, keyW))

		sep := lipgloss.NewStyle().
			Foreground(ColorDim).
			Background(ColorSurface).
			Render(" : ")

		valLines := formatValue(val, valW)
		// First line: key + separator + value
		firstVal := ""
		if len(valLines) > 0 {
			firstVal = valLines[0]
		}
		allLines = append(allLines, keyStr+sep+firstVal)

		// Continuation lines (for multi-line JSON): indented
		indent := lipgloss.NewStyle().
			Background(ColorSurface).
			Width(keyW + 3).
			Render("")
		for _, extra := range valLines[1:] {
			allLines = append(allLines, indent+extra)
		}
	}

	// Footer hint.
	allLines = append(allLines, "")
	allLines = append(allLines, lipgloss.NewStyle().
		Foreground(ColorDim).
		Background(ColorSurface).
		Render("Esc to close  j/k to scroll"))

	// Store line count for scroll clamping in Update.
	m.lineCount = len(allLines)

	// Apply scroll viewport.
	maxVisible := m.height - 6
	if maxVisible < 10 {
		maxVisible = 10
	}
	scrollOff := m.scrollOff
	if scrollOff > len(allLines)-maxVisible {
		scrollOff = len(allLines) - maxVisible
	}
	if scrollOff < 0 {
		scrollOff = 0
	}
	endIdx := scrollOff + maxVisible
	if endIdx > len(allLines) {
		endIdx = len(allLines)
	}

	content := strings.Join(allLines[scrollOff:endIdx], "\n")

	return StyleModal.
		Width(modalW).
		Render(content)
}

// --- Setters ---

// SetActive shows or hides the row detail modal.
func (m *RowDetailModel) SetActive(a bool) { m.active = a }

// IsActive returns whether the modal is visible.
func (m RowDetailModel) IsActive() bool { return m.active }

// SetSize stores terminal dimensions for layout.
func (m *RowDetailModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

// SetData populates the modal with row data.
func (m *RowDetailModel) SetData(data map[string]interface{}, props []string) {
	m.data = data
	m.props = props
	m.scrollOff = 0
}

// --- Helpers ---

// rowIdentifier picks the best label for the row header.
func rowIdentifier(data map[string]interface{}) string {
	for _, key := range []string{"displayName", "deviceName", "userPrincipalName", "id"} {
		if v, ok := data[key]; ok && v != nil {
			return fmt.Sprintf("%v", v)
		}
	}
	return "Row Detail"
}

// sortedKeys returns map keys in alphabetical order.
func sortedKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// longestKey returns the visual width of the longest property name.
func longestKey(props []string) int {
	m := 0
	for _, p := range props {
		if len(p) > m {
			m = len(p)
		}
	}
	return m
}

// formatValue returns one or more styled lines for a value based on its Go type.
func formatValue(v interface{}, maxW int) []string {
	if v == nil {
		s := lipgloss.NewStyle().
			Foreground(ColorDim).
			Background(ColorSurface).
			Italic(true).
			Render("(null)")
		return []string{s}
	}

	style := lipgloss.NewStyle().Background(ColorSurface)

	switch val := v.(type) {
	case bool:
		if val {
			return []string{style.Foreground(ColorGreen).Render("true")}
		}
		return []string{style.Foreground(ColorRed).Render("false")}

	case float64:
		s := fmt.Sprintf("%g", val)
		return []string{style.Foreground(ColorYellow).Render(s)}

	case string:
		if len(val) == 0 {
			return []string{style.Foreground(ColorDim).Italic(true).Render("(empty)")}
		}
		// Wrap long strings across multiple lines.
		return wrapStyled(val, maxW, style.Foreground(ColorCyan))

	case map[string]interface{}, []interface{}:
		data, err := json.MarshalIndent(val, "", "  ")
		if err != nil {
			return []string{style.Foreground(ColorDim).Render(fmt.Sprintf("%v", val))}
		}
		jsonLines := strings.Split(string(data), "\n")
		var result []string
		for _, line := range jsonLines {
			result = append(result, style.Foreground(ColorDim).Render(truncate(line, maxW)))
		}
		return result

	default:
		s := fmt.Sprintf("%v", val)
		return wrapStyled(s, maxW, style.Foreground(ColorPrimary))
	}
}

// wrapStyled splits text into lines of at most maxW runes, applying style.
func wrapStyled(s string, maxW int, style lipgloss.Style) []string {
	if maxW <= 0 {
		maxW = 1
	}
	runes := []rune(s)
	var lines []string
	for len(runes) > 0 {
		if len(runes) <= maxW {
			lines = append(lines, style.Render(string(runes)))
			break
		}
		lines = append(lines, style.Render(string(runes[:maxW])))
		runes = runes[maxW:]
	}
	return lines
}

package ui

import (
	"fmt"
	"image/color"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// ResultsCloseMsg is sent when the user presses Esc to close the results overlay.
type ResultsCloseMsg struct{}

// ResultsExportMsg is sent when the user presses 'e' to open the export modal.
type ResultsExportMsg struct{}

// ResultsActionMsg is sent when the user presses 'a' to open the action menu.
type ResultsActionMsg struct {
	SelectedRow map[string]interface{}
}

// ResultsBulkActionMsg is sent when the user presses 'a' with multiple rows selected.
type ResultsBulkActionMsg struct {
	SelectedRows []map[string]interface{}
}

// ResultsModel is the full-screen results overlay.
type ResultsModel struct {
	results   []map[string]interface{}
	props     []string
	cursor    int
	scrollX   int
	width     int
	height    int
	filter    string
	filtering bool
	filtered  []map[string]interface{} // subset matching filter
	selected  map[string]bool           // row keys of selected rows (survives filter changes)
	resource  string
	rowCount  int
	runAt     time.Time
}

// NewResults creates a new ResultsModel.
func NewResults() ResultsModel {
	return ResultsModel{}
}

func (m ResultsModel) Init() tea.Cmd { return nil }

func (m ResultsModel) Update(msg tea.Msg) (ResultsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			if m.filtering {
				m.filtering = false
				m.filter = ""
				m.filtered = m.results
				return m, nil
			}
			return m, func() tea.Msg { return ResultsCloseMsg{} }
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			rows := m.activeRows()
			if m.cursor < len(rows)-1 {
				m.cursor++
			}
		case "left", "h":
			if m.scrollX > 0 {
				m.scrollX--
			}
		case "right", "l":
			// Allow scrolling right only if there are hidden columns beyond visible range.
			if m.scrollX < len(m.props)-1 {
				m.scrollX++
			}
		case "enter":
			if m.filtering {
				m.filtering = false
				return m, nil
			}
			rows := m.activeRows()
			if m.cursor < len(rows) {
				row := rows[m.cursor]
				props := m.props
				return m, func() tea.Msg {
					return RowDetailMsg{Row: row, Props: props}
				}
			}
		case "space":
			if !m.filtering {
				rows := m.activeRows()
				if m.cursor < len(rows) {
					key := rowKey(rows[m.cursor])
					if m.selected[key] {
						delete(m.selected, key)
					} else {
						m.selected[key] = true
					}
				}
			}
		case "A":
			if !m.filtering {
				rows := m.activeRows()
				if len(m.selected) == len(rows) {
					m.selected = make(map[string]bool)
				} else {
					m.selected = make(map[string]bool)
					for _, row := range rows {
						m.selected[rowKey(row)] = true
					}
				}
			}
		case "e":
			return m, func() tea.Msg { return ResultsExportMsg{} }
		case "a":
			rows := m.activeRows()
			if len(m.selected) > 0 {
				var selectedRows []map[string]interface{}
				for _, row := range rows {
					if m.selected[rowKey(row)] {
						selectedRows = append(selectedRows, row)
					}
				}
				return m, func() tea.Msg {
					return ResultsBulkActionMsg{SelectedRows: selectedRows}
				}
			}
			if m.cursor < len(rows) {
				return m, func() tea.Msg {
					return ResultsActionMsg{SelectedRow: rows[m.cursor]}
				}
			}
		case "/":
			m.filtering = true
		case "backspace":
			if m.filtering && len(m.filter) > 0 {
				m.filter = m.filter[:len(m.filter)-1]
				m.applyFilter()
			}
		default:
			if m.filtering && len(msg.String()) == 1 {
				m.filter += msg.String()
				m.applyFilter()
			}
		}
	}
	return m, nil
}

// visibleColumns returns the range of column indices [start, end) that fit
// within the available width given the current scrollX offset. It also returns
// the column widths slice (only for visible columns).
func (m ResultsModel) visibleColumns(colWidths []int) (startCol, endCol int) {
	// Reserve space for: 1 leading space + checkbox(3) + 1 space = 5 chars.
	const checkboxOverhead = 5
	avail := m.width - checkboxOverhead
	if avail < 10 {
		avail = 10
	}

	startCol = m.scrollX
	if startCol >= len(m.props) {
		startCol = len(m.props) - 1
	}
	if startCol < 0 {
		startCol = 0
	}

	used := 0
	endCol = startCol
	for ci := startCol; ci < len(m.props); ci++ {
		w := colWidths[ci]
		sep := 0
		if ci > startCol {
			sep = 3 // " | " separator
		}
		if used+w+sep > avail && ci > startCol {
			break
		}
		used += w + sep
		endCol = ci + 1
	}
	return startCol, endCol
}

// resultsTruncate truncates a string to maxWidth, appending a dim "..." if cut.
// Unlike the global truncate() which uses "~", this renders the ellipsis with
// dim styling for a cleaner look in the results table.
func resultsTruncate(s string, maxWidth int, fg, bg color.Color) string {
	if maxWidth <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= maxWidth {
		return lipgloss.NewStyle().Foreground(fg).Background(bg).Render(s)
	}
	if maxWidth <= 3 {
		return lipgloss.NewStyle().Foreground(ColorDim).Background(bg).Render(s[:maxWidth])
	}
	// Truncate rune-by-rune checking visual width.
	result := ""
	for _, r := range s {
		candidate := result + string(r)
		if lipgloss.Width(candidate) > maxWidth-3 {
			return lipgloss.NewStyle().Foreground(fg).Background(bg).Render(result) +
				lipgloss.NewStyle().Foreground(ColorDim).Background(bg).Render("...")
		}
		result = candidate
	}
	return lipgloss.NewStyle().Foreground(fg).Background(bg).Render(result) +
		lipgloss.NewStyle().Foreground(ColorDim).Background(bg).Render("...")
}

// resultsTruncatePlain truncates without applying styles (for header line truncation).
func resultsTruncatePlain(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= maxWidth {
		return s
	}
	result := ""
	for _, r := range s {
		candidate := result + string(r)
		if lipgloss.Width(candidate) > maxWidth {
			return result
		}
		result = candidate
	}
	return result
}

func (m ResultsModel) View() string {
	rows := m.activeRows()

	var lines []string

	// Header bar.
	headerText := fmt.Sprintf(" Results: %s  %d rows", m.resource, len(rows))
	if rt := relativeTime(m.runAt); rt != "" {
		headerText += "  ran " + rt
	}
	headerText += strings.Repeat(" ", max(0, m.width-lipgloss.Width(headerText)-12))
	headerText += "[Esc] Close"

	header := lipgloss.NewStyle().
		Background(ColorPurpleDim).
		Foreground(ColorBright).
		Bold(true).
		Width(m.width).
		Render(headerText)
	lines = append(lines, header)

	if len(m.props) == 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("  No properties selected"))
		return m.padToHeight(lines)
	}

	// Calculate column widths and determine visible range.
	colWidths := m.computeColWidths(rows)
	startCol, endCol := m.visibleColumns(colWidths)

	// Separator characters.
	const colSep = " | "
	sepStyle := lipgloss.NewStyle().Foreground(ColorBorder).Background(ColorSurface)
	dimSepStyle := func(bg color.Color) string {
		return lipgloss.NewStyle().Foreground(ColorBorder).Background(bg).Render(colSep)
	}

	// Column headers.
	var headerCells []string
	for ci := startCol; ci < endCol; ci++ {
		p := m.props[ci]
		w := colWidths[ci]
		cell := lipgloss.NewStyle().
			Foreground(ColorPurpleBright).Background(ColorSurface).Bold(true).
			Width(w).Render(truncate(p, w))
		headerCells = append(headerCells, cell)
	}
	headerLine := " " + lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSurface).Render("   ") +
		" " + strings.Join(headerCells, sepStyle.Render(colSep))

	// Column indicator if not all columns are visible.
	if startCol > 0 || endCol < len(m.props) {
		indicator := fmt.Sprintf("  cols %d-%d of %d", startCol+1, endCol, len(m.props))
		padNeeded := m.width - lipgloss.Width(headerLine) - lipgloss.Width(indicator)
		if padNeeded > 0 {
			headerLine += lipgloss.NewStyle().Background(ColorSurface).Render(strings.Repeat(" ", padNeeded))
		}
		headerLine += lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSurface).Italic(true).Render(indicator)
	}
	lines = append(lines, lipgloss.NewStyle().Background(ColorSurface).Width(m.width).Render(
		resultsTruncatePlain(headerLine, m.width)))

	// Separator line.
	lines = append(lines, lipgloss.NewStyle().Foreground(ColorBorder).Background(ColorBg).
		Width(m.width).Render(strings.Repeat("\u2500", m.width)))

	// Data rows.
	maxVisible := m.height - 5 // header + col header + separator + footer + filter bar
	if maxVisible < 1 {
		maxVisible = 5
	}
	startRow := 0
	if m.cursor >= maxVisible {
		startRow = m.cursor - maxVisible + 1
	}
	endRow := startRow + maxVisible
	if endRow > len(rows) {
		endRow = len(rows)
	}

	for ri := startRow; ri < endRow; ri++ {
		row := rows[ri]
		isCursor := ri == m.cursor
		isChecked := m.selected[rowKey(row)]

		// Zebra striping with subtler alternation.
		rowBg := ColorBg
		if ri%2 == 0 {
			rowBg = ColorStripe
		}
		if isCursor {
			rowBg = ColorSelectBg
		}

		// Selection indicator.
		checkMark := "   "
		checkFg := ColorDim
		if isChecked {
			checkMark = " * "
			checkFg = ColorGreen
		}
		if isCursor && !isChecked {
			checkMark = " > "
			checkFg = ColorPurpleBright
		}
		if isCursor && isChecked {
			checkMark = " * "
			checkFg = ColorGreen
		}
		checkCell := lipgloss.NewStyle().Foreground(checkFg).Background(rowBg).Bold(isCursor).Render(checkMark)

		var cells []string
		for ci := startCol; ci < endCol; ci++ {
			p := m.props[ci]
			w := colWidths[ci]
			val := cellValue(row, p)

			// Uniform data color: primary for normal rows, bright for cursor.
			fg := ColorSecondary
			if isCursor {
				fg = ColorBright
			}

			cells = append(cells, lipgloss.NewStyle().Background(rowBg).Width(w).Render(
				resultsTruncate(val, w, fg, rowBg)))
		}
		line := " " + checkCell + " " + strings.Join(cells, dimSepStyle(rowBg))
		line = lipgloss.NewStyle().Background(rowBg).Width(m.width).Bold(isCursor).Render(
			resultsTruncatePlain(line, m.width))
		lines = append(lines, line)
	}

	// Filter bar.
	if m.filtering {
		filterLine := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("  / ") +
			lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(m.filter)
		lines = append(lines, filterLine)
	}

	// Footer with column navigation hint.
	footer := " [e] Export  [a] Action  [Space] Toggle  [A] All  [/] Find"
	if len(m.selected) > 0 {
		footer = fmt.Sprintf(" %d selected  |  [a] Bulk action  [Space] Toggle  [A] All", len(m.selected))
	}
	if startCol > 0 || endCol < len(m.props) {
		footer += "  [h/l] Scroll cols"
	}
	footerLine := lipgloss.NewStyle().
		Background(ColorSurface).
		Foreground(ColorDim).
		Width(m.width).
		Render(footer)
	lines = append(lines, footerLine)

	return m.padToHeight(lines)
}

func (m ResultsModel) padToHeight(lines []string) string {
	if m.height < 1 {
		return strings.Join(lines, "\n")
	}

	blank := lipgloss.NewStyle().
		Background(ColorBg).
		Width(m.width).
		Render("")

	for len(lines) < m.height {
		lines = append(lines, blank)
	}

	if len(lines) > m.height {
		lines = lines[:m.height]
	}

	return strings.Join(lines, "\n")
}

func (m *ResultsModel) applyFilter() {
	if m.filter == "" {
		m.filtered = m.results
		return
	}
	lf := strings.ToLower(m.filter)
	m.filtered = nil
	for _, row := range m.results {
		for _, p := range m.props {
			val := cellValue(row, p)
			if strings.Contains(strings.ToLower(val), lf) {
				m.filtered = append(m.filtered, row)
				break
			}
		}
	}
	if m.cursor >= len(m.filtered) && len(m.filtered) > 0 {
		m.cursor = len(m.filtered) - 1
	}
}

func (m ResultsModel) activeRows() []map[string]interface{} {
	if m.filtered != nil {
		return m.filtered
	}
	return m.results
}

// isIDColumn returns true for columns that typically hold GUIDs or opaque IDs.
func isIDColumn(name string) bool {
	lower := strings.ToLower(name)
	return lower == "id" || strings.HasSuffix(lower, "id") || strings.HasSuffix(lower, "_id")
}

// isBoolColumn returns true if sampled values look boolean.
func isBoolColumn(rows []map[string]interface{}, prop string, sampleSize int) bool {
	if sampleSize > len(rows) {
		sampleSize = len(rows)
	}
	for _, row := range rows[:sampleSize] {
		v := cellValue(row, prop)
		lower := strings.ToLower(v)
		if v != "" && lower != "true" && lower != "false" && lower != "<nil>" {
			return false
		}
	}
	return true
}

func (m ResultsModel) computeColWidths(rows []map[string]interface{}) []int {
	const (
		minCol = 8
		maxCol = 50
		idMax  = 14 // "abcdef01..." = 8 chars + "..." = 11, plus padding
	)

	widths := make([]int, len(m.props))
	// Start with header width as baseline.
	for i, p := range m.props {
		widths[i] = len(p) + 1 // slight padding beyond header text
	}

	// Sample data to find natural content widths.
	sampleSize := 50
	if len(rows) < sampleSize {
		sampleSize = len(rows)
	}
	for _, row := range rows[:sampleSize] {
		for i, p := range m.props {
			val := cellValue(row, p)
			vw := len(val)
			if vw > widths[i] {
				widths[i] = vw
			}
		}
	}

	// Apply column-type-aware constraints.
	for i, p := range m.props {
		if isIDColumn(p) {
			// GUIDs and IDs: cap short so they show a prefix + ellipsis.
			if widths[i] > idMax {
				widths[i] = idMax
			}
		} else if isBoolColumn(rows, p, sampleSize) {
			// Boolean columns: just enough for "false" + padding.
			if widths[i] > 8 {
				widths[i] = 8
			}
		}

		// Global min/max.
		if widths[i] < minCol {
			widths[i] = minCol
		}
		if widths[i] > maxCol {
			widths[i] = maxCol
		}
	}

	return widths
}

func cellValue(row map[string]interface{}, prop string) string {
	v, ok := row[prop]
	if !ok {
		return ""
	}
	return fmt.Sprintf("%v", v)
}

// --- Setters ---

// SetResults populates the results table.
// If props is empty, column names are extracted from the result data.
func (m *ResultsModel) SetResults(results []map[string]interface{}, props []string) {
	m.results = results
	m.filtered = results
	m.cursor = 0
	m.scrollX = 0
	m.filter = ""
	m.filtering = false
	m.selected = make(map[string]bool)
	m.rowCount = len(results)

	if len(props) == 0 && len(results) > 0 {
		seen := make(map[string]bool)
		for _, row := range results {
			for k := range row {
				if !seen[k] {
					seen[k] = true
					props = append(props, k)
				}
			}
		}
		sort.Strings(props)
	}
	m.props = props
}

// SetResource sets the resource name for the header.
func (m *ResultsModel) SetResource(r string) { m.resource = r }

// SetRunAt sets the time when the query was executed, used for dynamic elapsed display.
func (m *ResultsModel) SetRunAt(t time.Time) { m.runAt = t }

// SetSize sets the overlay dimensions.
func (m *ResultsModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

// ClearSelection resets the multi-select state.
func (m *ResultsModel) ClearSelection() { m.selected = make(map[string]bool) }

// SelectedCount returns the number of selected rows.
func (m ResultsModel) SelectedCount() int { return len(m.selected) }

// rowKey returns a unique string key for a row, using the "id" field if present.
func rowKey(row map[string]interface{}) string {
	if id, ok := row["id"]; ok {
		return fmt.Sprintf("%v", id)
	}
	// Stable fallback: sort keys for deterministic output.
	keys := make([]string, 0, len(row))
	for k := range row {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%s=%v;", k, row[k])
	}
	return b.String()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

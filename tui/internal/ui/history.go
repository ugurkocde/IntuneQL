package ui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/ugurkocde/IntuneQL/internal/history"
	"github.com/ugurkocde/IntuneQL/internal/query"
)

// HistoryLoadMsg is sent when the user presses 'e' to load a history entry into the builder.
type HistoryLoadMsg struct {
	State    query.State
	Resource string
}

// HistoryRunMsg is sent when the user presses Enter to re-run a history entry.
type HistoryRunMsg struct {
	State    query.State
	Resource string
}

// HistoryDeleteMsg is sent when the user presses 'd' to delete a history entry.
type HistoryDeleteMsg struct {
	ID string
}

// HistoryModel is the history mode view for browsing past query executions.
// It uses a two-pane layout: left pane lists entries, right pane shows details.
type HistoryModel struct {
	entries   []history.Entry
	cursor    int
	width     int
	height    int
	filter    string
	filtering bool
	filtered  []history.Entry
	focused   bool

	confirmDelete   bool
	confirmDeleteID string
}

// NewHistory creates a new HistoryModel.
func NewHistory() HistoryModel {
	return HistoryModel{}
}

// SetEntries populates the history model with entries.
func (m *HistoryModel) SetEntries(entries []history.Entry) {
	m.entries = entries
	m.applyFilter()
	if m.cursor >= len(m.filtered) && len(m.filtered) > 0 {
		m.cursor = len(m.filtered) - 1
	}
	if len(m.filtered) == 0 {
		m.cursor = 0
	}
}

// SetSize sets the view dimensions.
func (m *HistoryModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

// SetFocused sets whether this model has keyboard focus.
func (m *HistoryModel) SetFocused(focused bool) {
	m.focused = focused
}

// IsFiltering returns whether the history is in search/filter mode.
func (m HistoryModel) IsFiltering() bool { return m.filtering }

// Init implements tea.Model.
func (m HistoryModel) Init() tea.Cmd { return nil }

// Update handles key messages for the history view.
func (m HistoryModel) Update(msg tea.Msg) (HistoryModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		// Handle delete confirmation state first.
		if m.confirmDelete {
			switch msg.String() {
			case "y":
				id := m.confirmDeleteID
				m.confirmDelete = false
				m.confirmDeleteID = ""
				return m, func() tea.Msg {
					return HistoryDeleteMsg{ID: id}
				}
			default:
				// Any key other than 'y' cancels the confirmation.
				m.confirmDelete = false
				m.confirmDeleteID = ""
			}
			return m, nil
		}

		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
			}
		case "enter":
			if entry := m.selectedEntry(); entry != nil {
				e := *entry
				return m, func() tea.Msg {
					return HistoryRunMsg{State: e.QueryState, Resource: e.Resource}
				}
			}
		case "e":
			if entry := m.selectedEntry(); entry != nil {
				e := *entry
				return m, func() tea.Msg {
					return HistoryLoadMsg{State: e.QueryState, Resource: e.Resource}
				}
			}
		case "r":
			if entry := m.selectedEntry(); entry != nil {
				e := *entry
				return m, func() tea.Msg {
					return HistoryRunMsg{State: e.QueryState, Resource: e.Resource}
				}
			}
		case "d":
			if !m.filtering {
				if entry := m.selectedEntry(); entry != nil {
					m.confirmDelete = true
					m.confirmDeleteID = entry.ID
				}
			}
		case "/":
			m.filtering = !m.filtering
			if !m.filtering {
				m.filter = ""
				m.applyFilter()
				if m.cursor >= len(m.filtered) && len(m.filtered) > 0 {
					m.cursor = len(m.filtered) - 1
				}
			}
		case "backspace":
			if m.filtering && len(m.filter) > 0 {
				m.filter = m.filter[:len(m.filter)-1]
				m.applyFilter()
				if m.cursor >= len(m.filtered) && len(m.filtered) > 0 {
					m.cursor = len(m.filtered) - 1
				}
			}
		case "esc":
			if m.filtering {
				m.filtering = false
				m.filter = ""
				m.applyFilter()
				if m.cursor >= len(m.filtered) && len(m.filtered) > 0 {
					m.cursor = len(m.filtered) - 1
				}
			}
		default:
			if m.filtering && len(msg.String()) == 1 {
				m.filter += msg.String()
				m.applyFilter()
				if m.cursor >= len(m.filtered) && len(m.filtered) > 0 {
					m.cursor = len(m.filtered) - 1
				}
			}
		}
	}
	return m, nil
}

// View renders the two-pane history layout.
func (m HistoryModel) View() string {
	leftWidth := 30
	rightWidth := m.width - leftWidth - 5
	if rightWidth < 20 {
		rightWidth = 20
	}

	leftPane := m.renderList(leftWidth)
	rightPane := m.renderDetail(rightWidth)

	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, " ", rightPane)
}

// ViewSidebarContent renders the history list for embedding in the sidebar.
func (m HistoryModel) ViewSidebarContent(contentWidth, maxHeight int) string {
	var lines []string

	// Each entry takes 2 lines (resource + metadata), so halve the available height.
	maxVisible := maxHeight / 2
	if m.filtering {
		maxVisible--
	}
	if m.confirmDelete {
		maxVisible--
	}
	if maxVisible < 3 {
		maxVisible = 3
	}
	startIdx := 0
	if m.cursor >= maxVisible {
		startIdx = m.cursor - maxVisible + 1
	}
	endIdx := startIdx + maxVisible
	if endIdx > len(m.filtered) {
		endIdx = len(m.filtered)
	}

	if startIdx > 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg).Render("  ... more above"))
	}

	for i := startIdx; i < endIdx; i++ {
		entry := m.filtered[i]
		isCursor := i == m.cursor

		lines = append(lines, m.renderEntryRow(entry, isCursor, contentWidth))
	}

	if endIdx < len(m.filtered) {
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg).Render("  ... more below"))
	}

	if m.confirmDelete {
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorAmber).Background(ColorSidebarBg).Bold(true).
			Render("Delete? y=yes  any key=cancel"))
	}

	if m.filtering {
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg).Render("/ "+m.filter))
	}

	if len(m.filtered) == 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg).Render("  No history entries"))
	}

	return strings.Join(lines, "\n")
}

// ViewDetail renders the detail pane for the main content area.
func (m HistoryModel) ViewDetail(width, height int) string {
	return m.renderDetail(width)
}

// --- Rendering ---

func (m HistoryModel) renderEntryRow(entry history.Entry, isCursor bool, width int) string {
	timeStr := relativeTime(entry.ExecutedAt)
	rowInfo := fmt.Sprintf("%d rows", entry.RowCount)
	meta := rowInfo + " | " + timeStr

	// Truncate the resource name to leave room for the metadata line.
	maxResource := width - 2
	if maxResource < 10 {
		maxResource = 10
	}
	resourceName := truncate(entry.Resource, maxResource)

	if isCursor {
		line1 := StyleSelected.Width(width).Render(resourceName)
		line2 := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSelectBg).Width(width).Render("  " + meta)
		return line1 + "\n" + line2
	}

	resourceStr := lipgloss.NewStyle().Foreground(ColorCyan).Background(ColorSidebarBg).Width(width).Render(resourceName)
	metaStr := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg).Width(width).Render("  " + meta)
	return resourceStr + "\n" + metaStr
}

func (m HistoryModel) renderList(width int) string {
	contentWidth := width - 2

	header := lipgloss.NewStyle().Foreground(ColorPurple).Background(ColorBg).Bold(true).
		Render(fmt.Sprintf("History (%d)", len(m.filtered)))
	content := header + "\n" + m.ViewSidebarContent(contentWidth, m.height-3)

	borderStyle := StyleInactiveBorder
	if m.focused {
		borderStyle = StyleFocusBorder
	}
	return borderStyle.Width(width).Height(m.height).Render(fillBg(content, contentWidth))
}

func (m HistoryModel) renderDetail(width int) string {
	contentWidth := width - 2

	entry := m.selectedEntry()
	if entry == nil {
		content := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("Select an entry")
		return StyleInactiveBorder.Width(width).Height(m.height).Render(fillBg(content, contentWidth))
	}

	var lines []string

	// Resource
	lines = append(lines, StyleSectionLabel.Render("Resource: ")+
		lipgloss.NewStyle().Foreground(ColorCyan).Background(ColorBg).Render(entry.Resource))

	// Executed at
	lines = append(lines, StyleSectionLabel.Render("Executed: ")+
		lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(
			entry.ExecutedAt.Format("Jan 2, 2006 15:04:05")))

	// Duration
	if entry.Duration != "" {
		lines = append(lines, StyleSectionLabel.Render("Duration: ")+
			lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(entry.Duration))
	}

	// Row count
	lines = append(lines, StyleSectionLabel.Render("Rows: ")+
		lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(itoa(entry.RowCount)))

	lines = append(lines, "")

	// $select (properties)
	if len(entry.QueryState.SelectedProps) > 0 {
		lines = append(lines, StyleSectionLabel.Render("$select: ")+
			lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(
				truncate(strings.Join(entry.QueryState.SelectedProps, ", "), contentWidth-10)))
	}

	// $filter
	if len(entry.QueryState.Filters) > 0 {
		lines = append(lines, StyleSectionLabel.Render("$filter:"))
		for _, f := range entry.QueryState.Filters {
			val := f.Value.ToDisplayString()
			filterLine := fmt.Sprintf("  %s %s %s", f.Property, string(f.Operator), val)
			lines = append(lines, lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(
				truncate(filterLine, contentWidth)))
		}
	}

	// $top
	if entry.QueryState.Top > 0 {
		lines = append(lines, StyleSectionLabel.Render("$top: ")+
			lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(itoa(entry.QueryState.Top)))
	}

	lines = append(lines, "")

	// URL preview
	url := entry.QueryState.BuildURL()
	if url != "" {
		lines = append(lines, StyleSectionLabel.Render("URL:"))
		lines = append(lines, StyleURL.Render(truncate(url, contentWidth)))
	}

	lines = append(lines, "")

	// Actions
	lines = append(lines, lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorBg).Render("[Enter/r] Re-run query"))
	lines = append(lines, lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorBg).Render("[e]       Load into builder"))
	lines = append(lines, lipgloss.NewStyle().Foreground(ColorRed).Background(ColorBg).Render("[d]       Delete entry"))

	content := strings.Join(lines, "\n")
	return StyleInactiveBorder.Width(width).Height(m.height).Render(fillBg(content, contentWidth))
}

// --- Helpers ---

func (m HistoryModel) selectedEntry() *history.Entry {
	if len(m.filtered) == 0 || m.cursor >= len(m.filtered) {
		return nil
	}
	return &m.filtered[m.cursor]
}

func (m *HistoryModel) applyFilter() {
	if m.filter == "" {
		m.filtered = make([]history.Entry, len(m.entries))
		copy(m.filtered, m.entries)
		return
	}

	lf := strings.ToLower(m.filter)
	m.filtered = nil
	for i := range m.entries {
		if strings.Contains(strings.ToLower(m.entries[i].Resource), lf) {
			m.filtered = append(m.filtered, m.entries[i])
		}
	}
}

func relativeTime(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	default:
		return t.Format("Jan 2, 2006")
	}
}

package ui

import (
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/ugurkocde/IntuneQL/internal/query"
)

// QuerySource identifies where a saved query came from.
type QuerySource string

const (
	SourceBuiltIn   QuerySource = "built-in"
	SourceCommunity QuerySource = "community"
	SourcePersonal  QuerySource = "personal"
)

// SavedQuery is a minimal representation used by the library UI.
// The full type lives in the library package; this mirrors what the UI needs.
type SavedQuery struct {
	ID            string
	Name          string
	Description   string
	Category      string
	Tags          []string
	State         query.State
	Source        QuerySource
	Contributor   string
	ContributedAt string
	CreatedAt     string
}

// LibraryLoadMsg is sent when the user presses 'e' to load a query into the builder.
type LibraryLoadMsg struct {
	Query SavedQuery
}

// LibraryRunMsg is sent when the user presses Enter to run a query directly.
type LibraryRunMsg struct {
	Query SavedQuery
}

// LibraryDeleteMsg is sent when the user confirms deletion of a personal query.
type LibraryDeleteMsg struct {
	QueryID string
}

// LibraryStatusMsg is sent to display a status message from the library view.
type LibraryStatusMsg struct {
	Text  string
	Level string // "info", "warning", "error"
}

// --- Flat tree types ---

type libNode struct {
	category string
	queries  []SavedQuery
	expanded bool
}

type libRowKind int

const (
	libRowCategory libRowKind = iota
	libRowQuery
)

type libRow struct {
	kind    libRowKind
	label   string
	nodeIdx int
	qIdx    int         // index into libNode.queries (only for query rows)
	query   *SavedQuery // nil for category rows
}

// LibraryModel is the library mode view for browsing saved queries.
// It uses a flat collapsible tree (like the navigator) with a single cursor.
type LibraryModel struct {
	allQueries []SavedQuery
	nodes      []libNode
	flatRows   []libRow
	cursor     int

	filter    string
	filtering bool

	showDeleteModal bool
	deleteTarget    *SavedQuery

	width  int
	height int
}

// NewLibrary creates a new LibraryModel.
func NewLibrary() LibraryModel {
	return LibraryModel{}
}

func (m LibraryModel) Init() tea.Cmd { return nil }

func (m LibraryModel) Update(msg tea.Msg) (LibraryModel, tea.Cmd) {
	// Delete confirmation modal takes priority.
	if m.showDeleteModal {
		return m.updateDeleteModal(msg)
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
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
				case libRowCategory:
					m.nodes[row.nodeIdx].expanded = !m.nodes[row.nodeIdx].expanded
					m.rebuildFlatRows()
					if m.cursor >= len(m.flatRows) {
						m.cursor = len(m.flatRows) - 1
					}
				case libRowQuery:
					if row.query != nil {
						q := *row.query
						return m, func() tea.Msg { return LibraryRunMsg{Query: q} }
					}
				}
			}
		case "e":
			if m.cursor < len(m.flatRows) {
				row := m.flatRows[m.cursor]
				if row.kind == libRowQuery && row.query != nil {
					q := *row.query
					return m, func() tea.Msg { return LibraryLoadMsg{Query: q} }
				}
			}
		case "d":
			if m.cursor < len(m.flatRows) {
				row := m.flatRows[m.cursor]
				if row.kind == libRowQuery && row.query != nil {
					if row.query.Source == SourcePersonal {
						m.showDeleteModal = true
						m.deleteTarget = row.query
					} else {
						return m, func() tea.Msg {
							return LibraryStatusMsg{Text: "Only personal queries can be deleted", Level: "warning"}
						}
					}
				}
			}
		case "/":
			m.filtering = !m.filtering
			if !m.filtering {
				m.filter = ""
				m.rebuildFlatRows()
				if m.cursor >= len(m.flatRows) && len(m.flatRows) > 0 {
					m.cursor = len(m.flatRows) - 1
				}
			}
		case "backspace":
			if m.filtering && len(m.filter) > 0 {
				m.filter = m.filter[:len(m.filter)-1]
				m.rebuildFlatRows()
				if m.cursor >= len(m.flatRows) && len(m.flatRows) > 0 {
					m.cursor = len(m.flatRows) - 1
				}
			}
		case "esc":
			if m.filtering {
				m.filtering = false
				m.filter = ""
				m.rebuildFlatRows()
				if m.cursor >= len(m.flatRows) && len(m.flatRows) > 0 {
					m.cursor = len(m.flatRows) - 1
				}
			}
		default:
			if m.filtering && len(msg.String()) == 1 {
				m.filter += msg.String()
				m.rebuildFlatRows()
				if m.cursor >= len(m.flatRows) && len(m.flatRows) > 0 {
					m.cursor = len(m.flatRows) - 1
				}
			}
		}
	}
	return m, nil
}

// --- View ---

func (m LibraryModel) View() string {
	leftWidth := 26
	rightWidth := m.width - leftWidth - 5
	if rightWidth < 20 {
		rightWidth = 20
	}

	leftPane := m.renderTree(leftWidth)
	rightPane := m.renderDetail(rightWidth)

	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, " ", rightPane)
}

// ViewSidebarContent renders the flat tree for embedding in the sidebar.
func (m LibraryModel) ViewSidebarContent(contentWidth, maxHeight int) string {
	var lines []string

	// Scroll calculation. Reserve a line for the filter input when active.
	maxVisible := maxHeight
	if m.filtering {
		maxVisible--
	}
	if maxVisible < 5 {
		maxVisible = 5
	}
	startIdx := 0
	if m.cursor >= maxVisible {
		startIdx = m.cursor - maxVisible + 1
	}
	endIdx := startIdx + maxVisible
	if endIdx > len(m.flatRows) {
		endIdx = len(m.flatRows)
	}

	if startIdx > 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg).Render("  ... more above"))
	}

	for i := startIdx; i < endIdx; i++ {
		row := m.flatRows[i]
		isCursor := i == m.cursor

		switch row.kind {
		case libRowCategory:
			lines = append(lines, m.renderCategoryRow(row, i, isCursor, contentWidth))
		case libRowQuery:
			lines = append(lines, m.renderQueryRow(row, i, isCursor, contentWidth))
		}
	}

	if endIdx < len(m.flatRows) {
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg).Render("  ... more below"))
	}

	if m.filtering {
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg).Render("/ "+m.filter))
	}

	return strings.Join(lines, "\n")
}

func (m LibraryModel) renderCategoryRow(row libRow, idx int, isCursor bool, width int) string {
	node := m.nodes[row.nodeIdx]
	count := len(node.queries)
	visuallyExpanded := node.expanded || m.filter != ""
	arrow := "\u25b8" // right triangle (collapsed)
	arrowColor := ColorDim
	if visuallyExpanded {
		arrow = "\u25be" // down triangle (expanded)
		arrowColor = ColorPurple
	}

	if isCursor {
		label := fmt.Sprintf("%s %s (%d)", arrow, node.category, count)
		return StyleSelected.Width(width).Render(truncate(label, width))
	}

	arrowStr := lipgloss.NewStyle().Foreground(arrowColor).Background(ColorSidebarBg).Render(arrow)
	catStr := lipgloss.NewStyle().Foreground(ColorYellow).Background(ColorSidebarBg).Render(" " + node.category)
	countStr := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg).Render(fmt.Sprintf(" (%d)", count))
	line := arrowStr + catStr + countStr

	lineW := lipgloss.Width(line)
	if lineW < width {
		line += lipgloss.NewStyle().Background(ColorSidebarBg).Render(strings.Repeat(" ", width-lineW))
	}
	return line
}

func (m LibraryModel) renderQueryRow(row libRow, idx int, isCursor bool, width int) string {
	if row.query == nil {
		return ""
	}

	// Tree prefix.
	prefix := "\u251c " // middle item
	if m.isLastQueryInNode(idx) {
		prefix = "\u2514 " // last item
	}

	badge := m.renderBadge(row.query.Source)
	label := prefix + badge + row.query.Name

	if isCursor {
		return StyleSelected.Width(width).Render(truncate(label, width))
	}

	prefixStr := lipgloss.NewStyle().Foreground(ColorBorder).Background(ColorSidebarBg).Render(prefix)
	badgeStr := m.renderBadge(row.query.Source)
	nameStr := lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorSidebarBg).Render(row.query.Name)
	line := prefixStr + badgeStr + nameStr

	lineW := lipgloss.Width(line)
	if lineW < width {
		line += lipgloss.NewStyle().Background(ColorSidebarBg).Render(strings.Repeat(" ", width-lineW))
	}
	return truncate(line, width)
}

func (m LibraryModel) isLastQueryInNode(flatIdx int) bool {
	if flatIdx+1 >= len(m.flatRows) {
		return true
	}
	return m.flatRows[flatIdx+1].kind != libRowQuery ||
		m.flatRows[flatIdx+1].nodeIdx != m.flatRows[flatIdx].nodeIdx
}

// renderTree renders the tree with borders for standalone View().
func (m LibraryModel) renderTree(width int) string {
	contentWidth := width - 2
	content := m.ViewSidebarContent(contentWidth, m.height-2)
	return StyleFocusBorder.Width(width).Height(m.height).Render(fillBg(content, contentWidth))
}

// --- Query detail ---

func (m LibraryModel) renderDetail(width int) string {
	contentWidth := width - 2

	q := m.selectedQuery()
	if q == nil {
		content := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("Select a query")
		return StyleInactiveBorder.Width(width).Height(m.height).Render(fillBg(content, contentWidth))
	}

	var lines []string

	lines = append(lines, StyleSectionLabel.Render("Name: ")+
		lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(q.Name))
	lines = append(lines, StyleSectionLabel.Render("Resource: ")+
		lipgloss.NewStyle().Foreground(ColorCyan).Background(ColorBg).Render(q.State.Resource))

	// $select
	if len(q.State.SelectedProps) > 0 {
		lines = append(lines, StyleSectionLabel.Render("$select: ")+
			lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(
				truncate(strings.Join(q.State.SelectedProps, ", "), contentWidth-10),
			))
	}

	// $filter
	if len(q.State.Filters) > 0 {
		lines = append(lines, StyleSectionLabel.Render("$filter:"))
		for _, f := range q.State.Filters {
			val := f.Value.ToDisplayString()
			filterLine := fmt.Sprintf("  %s %s %s", f.Property, string(f.Operator), val)
			lines = append(lines, lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(
				truncate(filterLine, contentWidth),
			))
		}
	}

	// $top
	if q.State.Top > 0 {
		lines = append(lines, StyleSectionLabel.Render("$top: ")+
			lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(itoa(q.State.Top)))
	}

	lines = append(lines, "")

	// Source-specific info.
	switch q.Source {
	case SourceCommunity:
		if q.Contributor != "" {
			lines = append(lines, StyleContributor.Render("Contributed by: @"+q.Contributor))
		}
	case SourcePersonal:
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorAmber).Background(ColorBg).Render("Source: Personal"))
		if q.CreatedAt != "" {
			lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("Created: "+q.CreatedAt))
		}
	}

	lines = append(lines, "")

	// Actions.
	lines = append(lines, lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorBg).Render("[Enter] Run query"))
	lines = append(lines, lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorBg).Render("[e]     Load into builder"))
	if q.Source == SourcePersonal {
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorRed).Background(ColorBg).Render("[d]     Delete query"))
	}

	// Description.
	if q.Description != "" {
		lines = append(lines, "")
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render(
			truncate(q.Description, contentWidth),
		))
	}

	content := strings.Join(lines, "\n")
	return StyleInactiveBorder.Width(width).Height(m.height).Render(fillBg(content, contentWidth))
}

// ViewDetail renders the query detail pane for the main content area.
func (m LibraryModel) ViewDetail(width, height int) string {
	return m.renderDetail(width)
}

// --- Delete modal ---

func (m LibraryModel) updateDeleteModal(msg tea.Msg) (LibraryModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "y":
			if m.deleteTarget != nil {
				id := m.deleteTarget.QueryID()
				m.showDeleteModal = false
				m.deleteTarget = nil
				return m, func() tea.Msg { return LibraryDeleteMsg{QueryID: id} }
			}
		case "n", "esc":
			m.showDeleteModal = false
			m.deleteTarget = nil
		}
	}
	return m, nil
}

// RenderDeleteModal returns the delete confirmation overlay.
func (m LibraryModel) RenderDeleteModal(width, height int) string {
	if !m.showDeleteModal || m.deleteTarget == nil {
		return ""
	}

	name := m.deleteTarget.Name
	content := fmt.Sprintf(
		"Delete \"%s\"?\nThis cannot be undone.\n\n[y] Yes, delete    [n/Esc] Cancel",
		name,
	)

	return StyleModal.
		Width(46).
		Render(content)
}

// --- Node building & flat row management ---

func (m *LibraryModel) buildNodes() {
	catMap := make(map[string][]SavedQuery)
	for i := range m.allQueries {
		q := &m.allQueries[i]
		catMap[q.Category] = append(catMap[q.Category], *q)
	}

	// Collect and sort category names: alpha, Personal last.
	var cats []string
	hasPersonal := false
	for cat := range catMap {
		if cat == "Personal" {
			hasPersonal = true
			continue
		}
		cats = append(cats, cat)
	}
	sort.Strings(cats)
	if hasPersonal {
		cats = append(cats, "Personal")
	}

	m.nodes = make([]libNode, 0, len(cats))
	for _, cat := range cats {
		queries := catMap[cat]
		sort.Slice(queries, func(i, j int) bool {
			return queries[i].Name < queries[j].Name
		})
		m.nodes = append(m.nodes, libNode{
			category: cat,
			queries:  queries,
			expanded: false,
		})
	}
}

func (m *LibraryModel) rebuildFlatRows() {
	m.flatRows = nil
	lf := strings.ToLower(m.filter)

	for ni := range m.nodes {
		node := &m.nodes[ni]

		// When filtering, skip categories with no matching queries.
		if lf != "" {
			hasMatch := false
			if strings.Contains(strings.ToLower(node.category), lf) {
				hasMatch = true
			}
			if !hasMatch {
				for _, q := range node.queries {
					if m.queryMatchesFilter(q, lf) {
						hasMatch = true
						break
					}
				}
			}
			if !hasMatch {
				continue
			}
		}

		// Add category row.
		m.flatRows = append(m.flatRows, libRow{
			kind:    libRowCategory,
			label:   node.category,
			nodeIdx: ni,
		})

		// Add query rows if expanded (or if filtering, always show matching queries).
		showQueries := node.expanded || lf != ""
		if showQueries {
			for qi := range node.queries {
				q := &node.queries[qi]
				if lf != "" && !m.queryMatchesFilter(*q, lf) {
					continue
				}
				m.flatRows = append(m.flatRows, libRow{
					kind:    libRowQuery,
					label:   q.Name,
					nodeIdx: ni,
					qIdx:    qi,
					query:   q,
				})
			}
		}
	}
}

func (m LibraryModel) queryMatchesFilter(q SavedQuery, lf string) bool {
	if strings.Contains(strings.ToLower(q.Name), lf) {
		return true
	}
	if strings.Contains(strings.ToLower(q.Description), lf) {
		return true
	}
	for _, tag := range q.Tags {
		if strings.Contains(strings.ToLower(tag), lf) {
			return true
		}
	}
	return false
}

// --- Helpers ---

func (m LibraryModel) selectedQuery() *SavedQuery {
	if m.cursor >= len(m.flatRows) {
		return nil
	}
	row := m.flatRows[m.cursor]
	if row.kind != libRowQuery {
		return nil
	}
	return row.query
}

func (m LibraryModel) renderBadge(source QuerySource) string {
	switch source {
	case SourceBuiltIn:
		return lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSidebarBg).Render("[B] ")
	case SourceCommunity:
		return lipgloss.NewStyle().Foreground(ColorCyan).Background(ColorSidebarBg).Bold(true).Render("[C] ")
	case SourcePersonal:
		return lipgloss.NewStyle().Foreground(ColorAmber).Background(ColorSidebarBg).Bold(true).Render("[P] ")
	default:
		return "    "
	}
}

// QueryID returns the query ID (helper for delete).
func (q SavedQuery) QueryID() string {
	return q.ID
}

// --- Setters ---

// SetQueries populates the library with queries.
func (m *LibraryModel) SetQueries(queries []SavedQuery) {
	m.allQueries = queries
	m.buildNodes()
	m.rebuildFlatRows()
	m.cursor = 0
}

// SetSize sets the view dimensions.
func (m *LibraryModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

// IsDeleteModalOpen returns whether the delete confirmation modal is showing.
func (m LibraryModel) IsDeleteModalOpen() bool { return m.showDeleteModal }

// IsFiltering returns whether the library is in search/filter mode.
func (m LibraryModel) IsFiltering() bool { return m.filtering }

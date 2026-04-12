package ui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/ugurkocde/IntuneQL/internal/query"
	"github.com/ugurkocde/IntuneQL/internal/schema"
)

// SavePersonalQueryMsg is sent when the user presses 's' to save the current
// query state as a personal query.
type SavePersonalQueryMsg struct {
	State query.State
}

// QueryStateChangedMsg is sent whenever the builder state changes so the
// output pane and status bar can update.
type QueryStateChangedMsg struct {
	State query.State
}

// BuilderSection identifies which section of the builder has focus.
type BuilderSection int

const (
	SectionSelect BuilderSection = iota
	SectionFilter
)

// filterField identifies which part of a filter row is being edited.
type filterField int

const (
	filterFieldProperty filterField = iota
	filterFieldOperator
	filterFieldValue
)

// BuilderModel is the centre pane query builder.
type BuilderModel struct {
	resource *schema.Resource
	state    query.State
	focused  bool
	width    int
	height   int

	section      BuilderSection
	selectCursor int // cursor within the $select list
	filterCursor int // cursor within the $filter rows
	filterField  filterField

	// Inline editing for filter values.
	valueInput textinput.Model
	editingVal bool

	// Report action picker (for isPostReport resources).
	showReportPicker bool
	reportCursor     int
}

// NewBuilder creates a new BuilderModel.
func NewBuilder() BuilderModel {
	ti := textinput.New()
	ti.Prompt = ""
	ti.CharLimit = 256
	styles := textinput.DefaultStyles(true)
	styles.Focused.Text = lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg)
	styles.Cursor.Color = ColorPurple
	ti.SetStyles(styles)

	return BuilderModel{
		state:      query.DefaultState(),
		section:    SectionSelect,
		valueInput: ti,
	}
}

func (m BuilderModel) Init() tea.Cmd { return nil }

func (m BuilderModel) Update(msg tea.Msg) (BuilderModel, tea.Cmd) {
	if !m.focused {
		return m, nil
	}

	// When editing a filter value inline.
	if m.editingVal {
		return m.updateValueEdit(msg)
	}

	// Report action picker.
	if m.showReportPicker {
		return m.updateReportPicker(msg)
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+j":
			if m.section == SectionSelect {
				m.section = SectionFilter
			} else {
				m.section = SectionSelect
			}
		case "up", "k":
			m.moveCursorUp()
		case "down", "j":
			m.moveCursorDown()
		case "space": // space toggles select checkbox
			if m.section == SectionSelect {
				m.toggleProperty()
				return m, m.notifyChange
			}
		case "a": // select all
			if m.section == SectionSelect {
				m.selectAll()
				return m, m.notifyChange
			}
		case "x": // select none
			if m.section == SectionSelect {
				m.selectNone()
				return m, m.notifyChange
			}
		case "n": // add filter row
			if m.section == SectionFilter {
				m.addFilterRow()
				return m, m.notifyChange
			}
		case "d": // delete filter row
			if m.section == SectionFilter {
				m.deleteFilterRow()
				return m, m.notifyChange
			}
		case "enter":
			if m.section == SectionFilter && len(m.state.Filters) > 0 {
				m.startEditValue()
			}
		case "left", "h":
			if m.section == SectionFilter && len(m.state.Filters) > 0 {
				m.cycleFilterFieldLeft()
			}
		case "right", "l":
			if m.section == SectionFilter && len(m.state.Filters) > 0 {
				m.cycleFilterFieldRight()
			}
		case "s":
			return m, func() tea.Msg {
				return SavePersonalQueryMsg{State: m.state}
			}
		}
	}

	return m, nil
}

func (m BuilderModel) View() string {
	if m.resource == nil {
		title := lipgloss.NewStyle().
			Foreground(ColorSecondary).
			Background(ColorBg).
			Bold(true).
			Render("No Resource Selected")
		body := lipgloss.NewStyle().
			Foreground(ColorDim).
			Background(ColorBg).
			Render("Navigate to a resource in the sidebar\nand press Enter to start building queries.")
		hint := lipgloss.NewStyle().
			Foreground(ColorDim).
			Background(ColorBg).
			Render("Press Esc to navigate resources")
		placeholder := lipgloss.Place(
			m.width-2, m.height,
			lipgloss.Center, lipgloss.Center,
			title+"\n\n"+body+"\n\n"+hint,
			lipgloss.WithWhitespaceStyle(lipgloss.NewStyle().Background(ColorBg)),
		)
		return m.applyBorder(placeholder)
	}

	var sections []string

	// Report action picker overlay.
	if m.showReportPicker && m.resource.IsPostReport {
		sections = append(sections, m.renderReportPicker())
	} else {
		// $select section.
		sections = append(sections, m.renderSelect())
		sections = append(sections, "")
		// $filter section.
		sections = append(sections, m.renderFilter())
	}

	content := strings.Join(sections, "\n")
	return m.applyBorder(content)
}

// --- $select rendering ---

func (m BuilderModel) renderSelect() string {
	var lines []string
	headerStyle := StyleSectionTitle
	if m.section == SectionSelect && m.focused {
		headerStyle = lipgloss.NewStyle().Foreground(ColorPurple).Background(ColorBg).Bold(true).Underline(true)
	}
	header := headerStyle.Render("$select")
	if m.section == SectionSelect {
		header += lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("  space=toggle  a=all  x=none")
	}
	lines = append(lines, header)

	props := m.resource.Properties
	contentWidth := m.width - 6

	lines = append(lines, lipgloss.NewStyle().Foreground(ColorBorder).Background(ColorBg).Render(
		strings.Repeat("\u2500", contentWidth)))

	maxVisible := m.height / 2
	if maxVisible < 5 {
		maxVisible = 5
	}

	startIdx := 0
	if m.section == SectionSelect && m.selectCursor >= maxVisible {
		startIdx = m.selectCursor - maxVisible + 1
	}
	endIdx := startIdx + maxVisible
	if endIdx > len(props) {
		endIdx = len(props)
	}

	if startIdx > 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("  ... more above"))
	}

	for i := startIdx; i < endIdx; i++ {
		p := props[i]
		if !p.Selectable {
			continue
		}
		var checkMark string
		if m.isPropSelected(p.Name) {
			checkMark = lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorBg).Render("\u25C9") // filled circle
		} else {
			checkMark = lipgloss.NewStyle().Foreground(ColorBorder).Background(ColorBg).Render("\u25CB") // empty circle
		}

		label := checkMark + " " + lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(p.Name)
		typeHint := lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render(" (" + p.Type + ")")

		isCursor := m.section == SectionSelect && i == m.selectCursor && m.focused
		if isCursor {
			// Plain text for cursor row to apply uniform selection highlight.
			var ck string
			if m.isPropSelected(p.Name) {
				ck = "\u25C9"
			} else {
				ck = "\u25CB"
			}
			plainLabel := ck + " " + p.Name + " (" + p.Type + ")"
			line := StyleSelected.Width(contentWidth).Render(truncate(plainLabel, contentWidth))
			lines = append(lines, line)
		} else {
			lines = append(lines, truncate(label+typeHint, contentWidth))
		}
	}

	if endIdx < len(props) {
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("  ... more below"))
	}

	return strings.Join(lines, "\n")
}

// --- $filter rendering ---

func (m BuilderModel) renderFilter() string {
	var lines []string
	filterHeaderStyle := StyleSectionTitle
	if m.section == SectionFilter && m.focused {
		filterHeaderStyle = lipgloss.NewStyle().Foreground(ColorPurple).Background(ColorBg).Bold(true).Underline(true)
	}
	header := filterHeaderStyle.Render("$filter")
	if m.section == SectionFilter {
		header += lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("  n=add  d=del  enter=edit")
	}
	lines = append(lines, header)

	contentWidth := m.width - 6

	lines = append(lines, lipgloss.NewStyle().Foreground(ColorBorder).Background(ColorBg).Render(
		strings.Repeat("\u2500", contentWidth)))

	if len(m.state.Filters) == 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("  (no filters)"))
		return strings.Join(lines, "\n")
	}

	for i, f := range m.state.Filters {
		isCursor := m.section == SectionFilter && i == m.filterCursor && m.focused

		prop := f.Property
		if prop == "" {
			prop = "<property>"
		}
		op := string(f.Operator)
		if op == "" {
			op = "eq"
		}
		val := f.Value.ToDisplayString()
		if val == "" {
			val = "<value>"
		}

		// Highlight the active field.
		var propStr, opStr, valStr string
		if isCursor {
			switch m.filterField {
			case filterFieldProperty:
				propStr = StyleSelected.Render(prop)
				opStr = lipgloss.NewStyle().Foreground(ColorBlue).Background(ColorBg).Render(op)
				valStr = lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(val)
			case filterFieldOperator:
				propStr = lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(prop)
				opStr = StyleSelected.Render(op)
				valStr = lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(val)
			case filterFieldValue:
				propStr = lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(prop)
				opStr = lipgloss.NewStyle().Foreground(ColorBlue).Background(ColorBg).Render(op)
				if m.editingVal {
					valStr = m.valueInput.View()
				} else {
					valStr = StyleSelected.Render(val)
				}
			}
		} else {
			propStr = lipgloss.NewStyle().Foreground(ColorPrimary).Background(ColorBg).Render(prop)
			opStr = lipgloss.NewStyle().Foreground(ColorBlue).Background(ColorBg).Render(op)
			valStr = lipgloss.NewStyle().Foreground(ColorOrange).Background(ColorBg).Render(val)
		}

		sp := bgSp()
		line := lipgloss.NewStyle().Background(ColorBg).Render("  ") + propStr + sp + opStr + sp + valStr
		lines = append(lines, truncate(line, contentWidth))
	}

	return strings.Join(lines, "\n")
}

// --- Report action picker ---

func (m BuilderModel) renderReportPicker() string {
	var lines []string
	lines = append(lines, StyleSectionLabel.Render("Select Report Action"))
	lines = append(lines, "")

	for i, ra := range m.resource.ReportActions {
		label := "  " + ra.Label
		if i == m.reportCursor {
			label = StyleSelected.Render(label)
		}
		lines = append(lines, label)
	}

	lines = append(lines, "")
	lines = append(lines, lipgloss.NewStyle().Foreground(ColorDim).Background(ColorBg).Render("  Enter to select"))

	return strings.Join(lines, "\n")
}

// --- Update helpers ---

func (m *BuilderModel) moveCursorUp() {
	switch m.section {
	case SectionSelect:
		if m.selectCursor > 0 {
			m.selectCursor--
		}
	case SectionFilter:
		if m.filterCursor > 0 {
			m.filterCursor--
		}
	}
}

func (m *BuilderModel) moveCursorDown() {
	switch m.section {
	case SectionSelect:
		if m.resource != nil && m.selectCursor < len(m.resource.Properties)-1 {
			m.selectCursor++
		}
	case SectionFilter:
		if m.filterCursor < len(m.state.Filters)-1 {
			m.filterCursor++
		}
	}
}

func (m *BuilderModel) toggleProperty() {
	if m.resource == nil {
		return
	}
	props := m.resource.Properties
	if m.selectCursor >= len(props) {
		return
	}
	pName := props[m.selectCursor].Name
	if m.isPropSelected(pName) {
		// Remove.
		newProps := make([]string, 0, len(m.state.SelectedProps))
		for _, sp := range m.state.SelectedProps {
			if sp != pName {
				newProps = append(newProps, sp)
			}
		}
		m.state.SelectedProps = newProps
	} else {
		m.state.SelectedProps = append(m.state.SelectedProps, pName)
	}
}

func (m *BuilderModel) selectAll() {
	if m.resource == nil {
		return
	}
	m.state.SelectedProps = nil
	for _, p := range m.resource.Properties {
		if p.Selectable {
			m.state.SelectedProps = append(m.state.SelectedProps, p.Name)
		}
	}
}

func (m *BuilderModel) selectNone() {
	m.state.SelectedProps = nil
}

func (m BuilderModel) isPropSelected(name string) bool {
	for _, sp := range m.state.SelectedProps {
		if sp == name {
			return true
		}
	}
	return false
}

func (m *BuilderModel) addFilterRow() {
	// Default to first filterable property.
	prop := ""
	if m.resource != nil {
		for _, p := range m.resource.Properties {
			if p.Filterable {
				prop = p.Name
				break
			}
		}
	}
	m.state.Filters = append(m.state.Filters, query.FilterRow{
		Property: prop,
		Operator: query.OpEq,
		Active:   true,
	})
	m.filterCursor = len(m.state.Filters) - 1
}

func (m *BuilderModel) deleteFilterRow() {
	if len(m.state.Filters) == 0 {
		return
	}
	if m.filterCursor >= len(m.state.Filters) {
		return
	}
	m.state.Filters = append(m.state.Filters[:m.filterCursor], m.state.Filters[m.filterCursor+1:]...)
	if m.filterCursor >= len(m.state.Filters) && m.filterCursor > 0 {
		m.filterCursor--
	}
}

func (m *BuilderModel) cycleFilterFieldLeft() {
	if m.filterField > filterFieldProperty {
		m.filterField--
	}
}

func (m *BuilderModel) cycleFilterFieldRight() {
	if m.filterField < filterFieldValue {
		m.filterField++
	}
}

func (m *BuilderModel) startEditValue() {
	if m.filterCursor >= len(m.state.Filters) {
		return
	}

	// If the current field is property, cycle through filterable properties.
	if m.filterField == filterFieldProperty {
		m.cycleProperty()
		return
	}

	// If the current field is operator, cycle through operators.
	if m.filterField == filterFieldOperator {
		m.cycleOperator()
		return
	}

	// Value field: check for enum cycling first.
	f := m.state.Filters[m.filterCursor]
	if m.resource != nil {
		for _, p := range m.resource.Properties {
			if p.Name == f.Property && len(p.EnumValues) > 0 {
				m.cycleEnumValue(p.EnumValues)
				return
			}
		}
	}

	// Open text input for value editing.
	m.editingVal = true
	m.valueInput.SetValue(f.Value.Raw)
	m.valueInput.Focus()
}

func (m *BuilderModel) cycleProperty() {
	if m.resource == nil || m.filterCursor >= len(m.state.Filters) {
		return
	}

	filterableProps := m.getFilterableProps()
	if len(filterableProps) == 0 {
		return
	}

	current := m.state.Filters[m.filterCursor].Property
	idx := 0
	for i, p := range filterableProps {
		if p == current {
			idx = (i + 1) % len(filterableProps)
			break
		}
	}
	m.state.Filters[m.filterCursor].Property = filterableProps[idx]
}

func (m BuilderModel) getFilterableProps() []string {
	if m.resource == nil {
		return nil
	}
	var result []string
	for _, p := range m.resource.Properties {
		if p.Filterable {
			result = append(result, p.Name)
		}
	}
	return result
}

func (m *BuilderModel) cycleOperator() {
	if m.filterCursor >= len(m.state.Filters) {
		return
	}
	ops := []query.FilterOperator{
		query.OpEq, query.OpNe, query.OpGt, query.OpLt,
		query.OpGe, query.OpLe, query.OpStartsWith, query.OpContains,
	}
	current := m.state.Filters[m.filterCursor].Operator
	idx := 0
	for i, op := range ops {
		if op == current {
			idx = (i + 1) % len(ops)
			break
		}
	}
	m.state.Filters[m.filterCursor].Operator = ops[idx]
}

func (m *BuilderModel) cycleEnumValue(values []string) {
	if m.filterCursor >= len(m.state.Filters) || len(values) == 0 {
		return
	}
	current := m.state.Filters[m.filterCursor].Value.Raw
	// Strip surrounding quotes for comparison.
	cleanCurrent := strings.Trim(current, "'")
	idx := 0
	for i, v := range values {
		if v == cleanCurrent {
			idx = (i + 1) % len(values)
			break
		}
	}
	m.state.Filters[m.filterCursor].Value = query.FilterValue{
		Raw: "'" + values[idx] + "'",
	}
}

func (m BuilderModel) updateValueEdit(msg tea.Msg) (BuilderModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			val := m.valueInput.Value()
			if m.filterCursor < len(m.state.Filters) {
				m.state.Filters[m.filterCursor].Value = parseFilterValue(val)
			}
			m.editingVal = false
			m.valueInput.Blur()
			return m, m.notifyChange
		case "esc":
			m.editingVal = false
			m.valueInput.Blur()
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.valueInput, cmd = m.valueInput.Update(msg)
	return m, cmd
}

func (m BuilderModel) updateReportPicker(msg tea.Msg) (BuilderModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "k":
			if m.reportCursor > 0 {
				m.reportCursor--
			}
		case "down", "j":
			if m.resource != nil && m.reportCursor < len(m.resource.ReportActions)-1 {
				m.reportCursor++
			}
		case "enter":
			if m.resource != nil && m.reportCursor < len(m.resource.ReportActions) {
				m.state.ReportAction = m.resource.ReportActions[m.reportCursor].ID
				m.showReportPicker = false
				return m, m.notifyChange
			}
		case "esc":
			m.showReportPicker = false
		}
	}
	return m, nil
}

// parseFilterValue parses user input into a FilterValue, detecting relative dates.
func parseFilterValue(input string) query.FilterValue {
	input = strings.TrimSpace(input)
	if len(input) < 2 {
		return query.FilterValue{Raw: input}
	}

	unit := input[len(input)-1]
	numStr := input[:len(input)-1]

	var relUnit query.RelativeDateUnit
	switch unit {
	case 'd':
		relUnit = query.UnitDays
	case 'h':
		relUnit = query.UnitHours
	case 'w':
		relUnit = query.UnitWeeks
	default:
		return query.FilterValue{Raw: input}
	}

	n := 0
	for _, c := range numStr {
		if c < '0' || c > '9' {
			return query.FilterValue{Raw: input}
		}
		n = n*10 + int(c-'0')
	}
	if n <= 0 {
		return query.FilterValue{Raw: input}
	}

	return query.FilterValue{
		IsRelative:   true,
		RelativeN:    n,
		RelativeUnit: relUnit,
	}
}

func (m BuilderModel) notifyChange() tea.Msg {
	return QueryStateChangedMsg{State: m.state}
}

func (m BuilderModel) applyBorder(content string) string {
	borderStyle := StyleInactiveBorder
	if m.focused {
		borderStyle = StyleFocusBorder
	}
	contentWidth := m.width - 2
	return borderStyle.
		Width(m.width).
		Height(m.height).
		Render(fillBg(content, contentWidth))
}

// --- Public API ---

// SetResource sets the active resource and resets the builder state.
func (m *BuilderModel) SetResource(r *schema.Resource) {
	m.resource = r
	m.state = query.DefaultState()
	if r != nil {
		m.state.Resource = r.ID
		if r.ApiVersion != "" {
			m.state.APIVersion = r.ApiVersion
		}
		// Auto-select common properties: id + first 4 selectable.
		count := 0
		for _, p := range r.Properties {
			if p.Selectable && count < 5 {
				m.state.SelectedProps = append(m.state.SelectedProps, p.Name)
				count++
			}
		}
		// Show report picker for post-report resources.
		if r.IsPostReport && len(r.ReportActions) > 0 {
			m.showReportPicker = true
			m.reportCursor = 0
		}
	}
	m.selectCursor = 0
	m.filterCursor = 0
	m.editingVal = false
}

// SetState loads an existing query state into the builder (e.g., from library).
func (m *BuilderModel) SetState(s query.State) {
	m.state = s
	m.selectCursor = 0
	m.filterCursor = 0
	m.editingVal = false
	m.showReportPicker = false
}

// GetState returns the current query state.
func (m BuilderModel) GetState() query.State {
	return m.state
}

// SetFocused sets keyboard focus.
func (m *BuilderModel) SetFocused(f bool) { m.focused = f }

// SetSize sets the pane dimensions.
func (m *BuilderModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

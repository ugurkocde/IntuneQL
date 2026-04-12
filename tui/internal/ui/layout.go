package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// MinTermWidth is the minimum terminal width required.
const MinTermWidth = 100

// MinTermHeight is the minimum terminal height required.
const MinTermHeight = 30

// Mode constants used by the layout layer (mirrors app.AppMode values).
const (
	LayoutModeQuery     = 0
	LayoutModeLibrary   = 1
	LayoutModeWorkspace = 2
	LayoutModeHistory   = 3
)

// Minimum and default pane widths for resizable panels.
const (
	MinSidebarWidth = 20
	MaxSidebarWidth = 60
	MinOutputWidth  = 24
	MaxOutputWidth  = 60
	MinBuilderWidth = 20
)

// DragTarget identifies which divider is being dragged.
type DragTarget int

const (
	DragNone    DragTarget = iota
	DragSidebar            // divider between sidebar and builder
	DragOutput             // divider between builder and output
)

// LayoutModel holds references to all sub-components for composition.
// This is the central struct that the app model populates.
type LayoutModel struct {
	Sidebar   SidebarModel
	Navigator NavigatorModel
	Builder   BuilderModel
	Output    OutputModel
	Results   ResultsModel
	Library   LibraryModel
	Workspace WorkspaceModel
	StatusBar StatusBarModel
	CmdLine   CmdLineModel
	Help      HelpModel
	AIBar     AIBarModel
	Export       ExportModel
	RowDetail    RowDetailModel
	TabMenu      TabMenuModel
	ActionPicker ActionPickerModel
	BulkProgress BulkProgressModel
	History      HistoryModel
	ShowResults bool // when true, results replace the builder pane

	// Tabs for the top bar.
	Tabs      []WorkspaceTab
	ActiveTab int

	Width  int
	Height int

	// Dynamic panel widths (resizable via mouse drag).
	SidebarW int // current sidebar width
	OutputW  int // current output width

	// Mouse drag state.
	Dragging     DragTarget
	DragStartX   int
	DragStartW   int // width at drag start
	HoverDivider DragTarget // which divider the mouse is hovering over
}

// NewLayout creates a LayoutModel with all sub-components initialized.
func NewLayout() LayoutModel {
	return LayoutModel{
		Sidebar:   NewSidebar(),
		Builder:   NewBuilder(),
		Output:    NewOutput(),
		Results:   NewResults(),
		Library:   NewLibrary(),
		Workspace: NewWorkspace(),
		StatusBar: NewStatusBar(),
		CmdLine:   NewCmdLine(),
		Help:      NewHelp(),
		AIBar:     NewAIBar(),
		Export:       NewExport(),
		RowDetail:    NewRowDetail(),
		TabMenu:      NewTabMenu(),
		ActionPicker: NewActionPicker(),
		BulkProgress: NewBulkProgress(),
		History:      NewHistory(),
		SidebarW:  SidebarWidth,
		OutputW:   OutputWidth,
	}
}

// SidebarDividerX returns the X coordinate of the sidebar/builder divider.
func (m *LayoutModel) SidebarDividerX() int {
	return m.SidebarW
}

// OutputDividerX returns the X coordinate of the builder/output divider.
func (m *LayoutModel) OutputDividerX() int {
	return m.Width - m.OutputW
}

// HandleMousePress checks if a mouse press is on a divider and starts dragging.
func (m *LayoutModel) HandleMousePress(x, y int) {
	// Only handle presses in the content area (below tab bar).
	sideDiv := m.SidebarDividerX()
	outDiv := m.OutputDividerX()

	if x >= sideDiv-1 && x <= sideDiv+1 {
		m.Dragging = DragSidebar
		m.DragStartX = x
		m.DragStartW = m.SidebarW
	} else if x >= outDiv-1 && x <= outDiv+1 {
		m.Dragging = DragOutput
		m.DragStartX = x
		m.DragStartW = m.OutputW
	}
}

// HandleMouseDrag updates panel widths during a drag.
func (m *LayoutModel) HandleMouseDrag(x int) {
	switch m.Dragging {
	case DragSidebar:
		newW := m.DragStartW + (x - m.DragStartX)
		if newW < MinSidebarWidth {
			newW = MinSidebarWidth
		}
		if newW > MaxSidebarWidth {
			newW = MaxSidebarWidth
		}
		// Ensure builder still has minimum width.
		builderW := m.Width - newW - m.OutputW - 2 // 2 for dividers
		if builderW < MinBuilderWidth {
			newW = m.Width - MinBuilderWidth - m.OutputW - 2
		}
		if newW >= MinSidebarWidth {
			m.SidebarW = newW
		}
	case DragOutput:
		// Output divider: dragging left increases output, right decreases.
		delta := x - m.DragStartX
		newW := m.DragStartW - delta
		if newW < MinOutputWidth {
			newW = MinOutputWidth
		}
		if newW > MaxOutputWidth {
			newW = MaxOutputWidth
		}
		// Ensure builder still has minimum width.
		builderW := m.Width - m.SidebarW - newW - 2
		if builderW < MinBuilderWidth {
			newW = m.Width - m.SidebarW - MinBuilderWidth - 2
		}
		if newW >= MinOutputWidth {
			m.OutputW = newW
		}
	}
}

// HandleMouseRelease stops dragging.
func (m *LayoutModel) HandleMouseRelease() {
	m.Dragging = DragNone
}

// HandleMouseMove updates hover state for divider highlighting.
func (m *LayoutModel) HandleMouseMove(x, y int) {
	sideDiv := m.SidebarDividerX()
	outDiv := m.OutputDividerX()

	if x >= sideDiv-1 && x <= sideDiv+1 {
		m.HoverDivider = DragSidebar
	} else if x >= outDiv-1 && x <= outDiv+1 {
		m.HoverDivider = DragOutput
	} else {
		m.HoverDivider = DragNone
	}
}

// CursorEscapeSeq returns the OSC 22 escape sequence to set the mouse pointer
// shape based on the current hover/drag state. Modern terminals (Kitty, WezTerm,
// Ghostty, foot) change the pointer cursor accordingly.
func (m *LayoutModel) CursorEscapeSeq() string {
	if m.Dragging != DragNone || m.HoverDivider != DragNone {
		return "\x1b]22;col-resize\x07"
	}
	return "\x1b]22;default\x07"
}

// RenderWithSidebar renders the unified layout with a persistent sidebar on the left.
// The mode parameter determines what sub-content appears in the sidebar and what the
// main content area shows.
func RenderWithSidebar(m *LayoutModel, mode int, width, height int) string {
	if width < MinTermWidth || height < MinTermHeight {
		return renderTooSmall(width, height)
	}

	// Calculate vertical slices.
	tabBarHeight := 2 // tab labels + underline
	statusBarHeight := 1
	cmdLineHeight := 1
	aiBarHeight := 0
	if m.AIBar.IsActive() {
		aiBarHeight = 3
	}
	contentHeight := height - tabBarHeight - statusBarHeight - cmdLineHeight - aiBarHeight

	// Top bar: tabs.
	topBar := renderTabBar(m.Tabs, m.ActiveTab, width)

	// Sidebar dimensions (dynamic width).
	sidebarWidth := m.SidebarW
	m.Sidebar.SetSize(sidebarWidth, contentHeight)

	// Compute sub-content for the sidebar based on mode.
	subContentWidth := sidebarWidth - 2
	subContentHeight := m.Sidebar.SubContentHeight()
	var subContent string

	switch mode {
	case LayoutModeQuery:
		subContent = m.Navigator.ViewContent(subContentWidth, subContentHeight)
	case LayoutModeLibrary:
		subContent = m.Library.ViewSidebarContent(subContentWidth, subContentHeight)
	case LayoutModeWorkspace:
		subContent = m.Workspace.ViewSidebarContent(subContentWidth, subContentHeight)
	case LayoutModeHistory:
		subContent = m.History.ViewSidebarContent(subContentWidth, subContentHeight)
	}

	sidebarView := m.Sidebar.View(subContent)

	// Main content area (1 char for sidebar divider).
	mainWidth := width - sidebarWidth - 1
	var mainContent string

	switch mode {
	case LayoutModeQuery:
		mainContent = renderQueryContent(m, mainWidth, contentHeight)
	case LayoutModeLibrary:
		m.Library.SetSize(mainWidth, contentHeight)
		mainContent = m.Library.ViewDetail(mainWidth, contentHeight)
	case LayoutModeWorkspace:
		m.Workspace.SetSize(mainWidth, contentHeight)
		mainContent = m.Workspace.ViewDetail(mainWidth, contentHeight)
	case LayoutModeHistory:
		m.History.SetSize(mainWidth, contentHeight)
		mainContent = m.History.ViewDetail(mainWidth, contentHeight)
	}

	sidebarDivHighlight := m.HoverDivider == DragSidebar || m.Dragging == DragSidebar
	divider := renderDivider(contentHeight, sidebarDivHighlight)
	contentRow := lipgloss.JoinHorizontal(lipgloss.Top, sidebarView, divider, mainContent)

	// Stack vertically.
	sections := []string{topBar, contentRow}

	if m.AIBar.IsActive() {
		m.AIBar.SetWidth(width)
		sections = append(sections, m.AIBar.View())
	}

	m.StatusBar.SetWidth(width)
	sections = append(sections, m.StatusBar.View())

	m.CmdLine.SetWidth(width)
	sections = append(sections, m.CmdLine.View())

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

// renderQueryContent renders the builder + output panes for query mode.
// When ShowResults is true, the results table replaces the builder pane.
func renderQueryContent(m *LayoutModel, mainWidth, contentHeight int) string {
	outWidth := m.OutputW
	builderWidth := mainWidth - outWidth - 1 // 1 for divider
	if builderWidth < MinBuilderWidth {
		builderWidth = MinBuilderWidth
	}

	m.Output.SetSize(outWidth, contentHeight)
	outputView := m.Output.View()
	outputDivHighlight := m.HoverDivider == DragOutput || m.Dragging == DragOutput
	divider := renderDivider(contentHeight, outputDivHighlight)

	var leftPane string
	if m.ShowResults {
		m.Results.SetSize(builderWidth, contentHeight)
		leftPane = m.Results.View()
	} else {
		m.Builder.SetSize(builderWidth, contentHeight)
		leftPane = m.Builder.View()
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, divider, outputView)
}

// RenderResultsModals overlays row-detail and export modals on the base
// content when results are active. Called from the main View() method.
func RenderResultsModals(base string, m *LayoutModel, width, height int) string {
	// Overlay row detail modal if active.
	if m.RowDetail.IsActive() {
		m.RowDetail.SetSize(width, height)
		modal := m.RowDetail.View()
		if modal != "" {
			base = OverlayCenter(base, modal, width, height)
		}
	}

	// Overlay export modal if active.
	if m.Export.IsActive() {
		modal := m.Export.View()
		base = OverlayCenter(base, modal, width, height)
	}

	// Overlay action picker if active.
	if m.ActionPicker.IsActive() {
		modal := m.ActionPicker.View()
		base = OverlayCenter(base, modal, width, height)
	}

	// Overlay bulk progress if active.
	if m.BulkProgress.IsActive() {
		modal := m.BulkProgress.View()
		base = OverlayCenter(base, modal, width, height)
	}

	return base
}

// RenderHelpOverlay renders the help overlay centered on screen.
func RenderHelpOverlay(base string, m *LayoutModel, width, height int) string {
	m.Help.SetSize(width, height)
	modal := m.Help.View()
	if modal == "" {
		return base
	}
	return OverlayCenter(base, modal, width, height)
}

// RenderAuthModal renders the Microsoft Graph sign-in overlay.
func RenderAuthModal(message string, width, height int) string {
	const modalW = 60

	title := lipgloss.NewStyle().
		Foreground(ColorPurple).
		Background(ColorSurface).
		Bold(true).
		Width(modalW).
		Render("Sign In")

	separator := lipgloss.NewStyle().
		Background(ColorSurface).
		Width(modalW).
		Render(" ")

	content := lipgloss.NewStyle().
		Foreground(ColorBright).
		Background(ColorSurface).
		Width(modalW).
		Render(message)

	waiting := lipgloss.NewStyle().
		Foreground(ColorAmber).
		Background(ColorSurface).
		Italic(true).
		Width(modalW).
		Render("Waiting for sign-in...")

	body := lipgloss.JoinVertical(lipgloss.Left, title, separator, content, waiting)

	return StyleModal.
		Width(64).
		Render(body)
}

// --- Tab bar ---

var appVersion string

// SetAppVersion sets the version displayed in the tab bar.
func SetAppVersion(v string) { appVersion = v }

func renderTabBar(tabs []WorkspaceTab, activeIdx int, width int) string {
	var parts []string

	for i, tab := range tabs {
		name := tab.Name
		if len(name) > 16 {
			name = name[:16]
		}
		label := fmt.Sprintf("%d %s", i+1, name)
		if i == activeIdx {
			parts = append(parts, StyleTabActive.Render(label))
		} else {
			parts = append(parts, StyleTabInactive.Render(label))
		}
		sp := lipgloss.NewStyle().Background(ColorSurface).Render(" ")
		parts = append(parts, sp)
	}

	parts = append(parts, StyleTabInactive.Render("+"))

	tabLine := strings.Join(parts, "")
	tabLineWidth := lipgloss.Width(tabLine)

	hint := lipgloss.NewStyle().
		Foreground(ColorDim).
		Background(ColorSurface).
		Render("Ctrl+P Tab Menu ")

	hintWidth := lipgloss.Width(hint)
	gapWidth := width - tabLineWidth - hintWidth
	if gapWidth < 1 {
		pad := lipgloss.NewStyle().Background(ColorSurface)
		remaining := width - tabLineWidth
		if remaining > 0 {
			tabLine += pad.Render(strings.Repeat(" ", remaining))
		}
		underline := lipgloss.NewStyle().Foreground(ColorBorder).Background(ColorBg).
			Render(strings.Repeat("\u2501", width))
		return tabLine + "\n" + underline
	}

	gap := lipgloss.NewStyle().
		Background(ColorSurface).
		Render(strings.Repeat(" ", gapWidth))

	topLine := tabLine + gap + hint

	// Heavy underline below tabs.
	underline := lipgloss.NewStyle().Foreground(ColorBorder).Background(ColorBg).
		Render(strings.Repeat("\u2501", width))

	return topLine + "\n" + underline
}

// RenderAuthOverlay renders the auth modal centered on screen.
func RenderAuthOverlay(base string, width, height int) string {
	modal := RenderAuthModal("Signing in via Microsoft Graph...", width, height)
	return OverlayCenter(base, modal, width, height)
}

// OverlayCenter places overlay content centered on a background,
// preserving the base content visible around the overlay.
func OverlayCenter(base, overlay string, width, height int) string {
	bgLines := strings.Split(base, "\n")
	fgLines := strings.Split(overlay, "\n")

	fgH := len(fgLines)
	fgW := lipgloss.Width(overlay)

	startRow := (height - fgH) / 2
	startCol := (width - fgW) / 2
	if startRow < 0 {
		startRow = 0
	}
	if startCol < 0 {
		startCol = 0
	}

	bgFill := lipgloss.NewStyle().Background(ColorBg)

	// Ensure background has at least height lines.
	for len(bgLines) < height {
		bgLines = append(bgLines, bgFill.Render(strings.Repeat(" ", width)))
	}

	for i, fgLine := range fgLines {
		row := startRow + i
		if row >= height || row >= len(bgLines) {
			break
		}

		bgLine := bgLines[row]

		// Left: first startCol visual columns from the base line.
		left := ansi.Truncate(bgLine, startCol, "")
		leftW := lipgloss.Width(left)
		if leftW < startCol {
			left += bgFill.Render(strings.Repeat(" ", startCol-leftW))
		}

		// Right: fill remaining width with background.
		fgLineW := lipgloss.Width(fgLine)
		rightW := width - startCol - fgLineW
		var right string
		if rightW > 0 {
			right = bgFill.Render(strings.Repeat(" ", rightW))
		}

		// Reset ANSI state between left portion and overlay to prevent
		// color bleed from the truncated base line.
		bgLines[row] = left + "\x1b[0m" + fgLine + right
	}

	if len(bgLines) > height {
		bgLines = bgLines[:height]
	}

	return strings.Join(bgLines, "\n")
}

// renderDivider creates a vertical divider line spanning the given height.
// When highlighted, shows a brighter color and resize cursor glyph.
func renderDivider(height int, highlighted bool) string {
	fg := ColorBorder
	ch := "\u2502" // thin vertical line
	if highlighted {
		fg = ColorPurpleBright
		ch = "\u2503" // heavy vertical line
	}
	style := lipgloss.NewStyle().
		Foreground(fg).
		Background(ColorBg)
	lines := make([]string, height)
	for i := range lines {
		lines[i] = style.Render(ch)
	}
	return strings.Join(lines, "\n")
}

// --- Utility ---

func renderTooSmall(width, height int) string {
	msg := lipgloss.NewStyle().
		Foreground(ColorAmber).
		Background(ColorBg).
		Bold(true).
		Render("Terminal too small")
	hint := lipgloss.NewStyle().
		Foreground(ColorDim).
		Background(ColorBg).
		Render("Minimum: 100x30")
	size := lipgloss.NewStyle().
		Foreground(ColorDim).
		Background(ColorBg).
		Render("Current: " + itoa(width) + "x" + itoa(height))

	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center,
		msg+"\n"+hint+"\n"+size)
}

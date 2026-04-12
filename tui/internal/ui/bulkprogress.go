package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

// BulkActionError represents a single device failure during bulk execution.
type BulkActionError struct {
	DeviceName string
	Error      string
}

// BulkActionProgressMsg is sent during bulk action execution to update progress.
type BulkActionProgressMsg struct {
	Completed int
	Total     int
	Failed    int
	Errors    []BulkActionError
}

// BulkActionCompleteMsg is sent when bulk action execution finishes.
type BulkActionCompleteMsg struct {
	Succeeded int
	Failed    int
	Errors    []BulkActionError
}

// BulkProgressModel is a modal overlay showing progress during bulk action execution.
type BulkProgressModel struct {
	active    bool
	action    string
	total     int
	completed int
	failed    int
	errors    []BulkActionError
	width     int
	height    int
}

// NewBulkProgress creates a new BulkProgressModel.
func NewBulkProgress() BulkProgressModel {
	return BulkProgressModel{}
}

// Start activates the progress overlay with initial state.
func (m *BulkProgressModel) Start(action string, total int) {
	m.active = true
	m.action = action
	m.total = total
	m.completed = 0
	m.failed = 0
	m.errors = nil
}

// Close deactivates the progress overlay.
func (m *BulkProgressModel) Close() {
	m.active = false
}

// IsActive returns whether the overlay is visible.
func (m BulkProgressModel) IsActive() bool { return m.active }

// SetSize stores the terminal dimensions for centering.
func (m *BulkProgressModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

// UpdateProgress updates the counters from a progress message.
func (m *BulkProgressModel) UpdateProgress(msg BulkActionProgressMsg) {
	m.completed = msg.Completed
	m.failed = msg.Failed
	m.errors = msg.Errors
}

// View renders the progress modal.
func (m BulkProgressModel) View() string {
	if !m.active {
		return ""
	}

	const modalW = 50

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorPurple).
		Background(ColorSurface)

	textStyle := lipgloss.NewStyle().
		Foreground(ColorBright).
		Background(ColorSurface)

	dimStyle := lipgloss.NewStyle().
		Foreground(ColorDim).
		Background(ColorSurface)

	errStyle := lipgloss.NewStyle().
		Foreground(ColorRed).
		Background(ColorSurface)

	var b strings.Builder

	b.WriteString(titleStyle.Render(fmt.Sprintf("Running %s...", m.action)))
	b.WriteString("\n\n")

	// Progress counter.
	b.WriteString(textStyle.Render(fmt.Sprintf("%d / %d devices", m.completed, m.total)))
	b.WriteString("\n")

	// Progress bar.
	barWidth := modalW - 4
	filled := 0
	if m.total > 0 {
		filled = (m.completed * barWidth) / m.total
	}
	if filled > barWidth {
		filled = barWidth
	}
	bar := "[" + strings.Repeat("=", filled)
	if filled < barWidth {
		bar += ">"
		bar += strings.Repeat(" ", barWidth-filled-1)
	}
	bar += "]"
	b.WriteString(dimStyle.Render(bar))

	// Error list.
	if len(m.errors) > 0 {
		b.WriteString("\n\n")
		b.WriteString(errStyle.Render(fmt.Sprintf("%d failed:", m.failed)))
		maxShow := 5
		for i, e := range m.errors {
			if i >= maxShow {
				b.WriteString("\n")
				b.WriteString(dimStyle.Render(fmt.Sprintf("  ... and %d more", len(m.errors)-maxShow)))
				break
			}
			b.WriteString("\n")
			b.WriteString(errStyle.Render(fmt.Sprintf("  %s: %s", e.DeviceName, e.Error)))
		}
	}

	return StyleModal.
		Width(modalW + 4).
		Render(b.String())
}

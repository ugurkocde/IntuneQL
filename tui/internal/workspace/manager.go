package workspace

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/ugurkocde/IntuneQL/internal/query"
)

const (
	// MaxTabs is the maximum number of open tabs.
	MaxTabs = 8
	// MaxTabNameLen is the maximum display length for tab names.
	MaxTabNameLen = 16
)

// Tab represents a single workspace tab with its own query state and results.
type Tab struct {
	ID         string                   `json:"id"`
	Name       string                   `json:"name"`
	QueryState query.State              `json:"queryState"`
	Results    []map[string]interface{} `json:"-"` // not persisted
	ResultsAt  time.Time                `json:"-"` // not persisted
}

// Manager manages the collection of workspace tabs.
type Manager struct {
	Tabs      []Tab `json:"tabs"`
	ActiveIdx int   `json:"activeIdx"`
}

// NewManager creates a Manager with a single default tab.
func NewManager() *Manager {
	m := &Manager{}
	m.NewTab()
	return m
}

// NewTab creates a new tab and returns its index.
// Returns -1 if the maximum number of tabs has been reached.
func (m *Manager) NewTab() int {
	if len(m.Tabs) >= MaxTabs {
		return -1
	}

	tab := Tab{
		ID:         uuid.New().String()[:8],
		Name:       fmt.Sprintf("Tab %d", len(m.Tabs)+1),
		QueryState: query.DefaultState(),
	}

	m.Tabs = append(m.Tabs, tab)
	idx := len(m.Tabs) - 1
	m.ActiveIdx = idx
	return idx
}

// CloseTab removes the tab at the given index.
// If the last tab is closed, a new default tab is created.
func (m *Manager) CloseTab(idx int) {
	if idx < 0 || idx >= len(m.Tabs) {
		return
	}

	m.Tabs = append(m.Tabs[:idx], m.Tabs[idx+1:]...)

	// Ensure at least one tab exists
	if len(m.Tabs) == 0 {
		m.NewTab()
		return
	}

	// Adjust active index
	if m.ActiveIdx >= len(m.Tabs) {
		m.ActiveIdx = len(m.Tabs) - 1
	} else if m.ActiveIdx > idx {
		m.ActiveIdx--
	}
}

// NextTab advances the active tab to the next one, wrapping around.
func (m *Manager) NextTab() {
	if len(m.Tabs) <= 1 {
		return
	}
	m.ActiveIdx = (m.ActiveIdx + 1) % len(m.Tabs)
}

// PrevTab moves the active tab to the previous one, wrapping around.
func (m *Manager) PrevTab() {
	if len(m.Tabs) <= 1 {
		return
	}
	m.ActiveIdx = (m.ActiveIdx - 1 + len(m.Tabs)) % len(m.Tabs)
}

// RenameTab sets the name of the tab at the given index, truncating to MaxTabNameLen.
func (m *Manager) RenameTab(idx int, name string) {
	if idx < 0 || idx >= len(m.Tabs) {
		return
	}
	if len(name) > MaxTabNameLen {
		name = name[:MaxTabNameLen]
	}
	m.Tabs[idx].Name = name
}

// CloseOtherTabs removes all tabs except the one at keepIdx.
func (m *Manager) CloseOtherTabs(keepIdx int) {
	if keepIdx < 0 || keepIdx >= len(m.Tabs) {
		return
	}
	m.Tabs = []Tab{m.Tabs[keepIdx]}
	m.ActiveIdx = 0
}

// DuplicateTab creates a copy of the tab at idx and inserts it after.
// Returns the new tab's index, or -1 if the max tab limit is reached.
func (m *Manager) DuplicateTab(idx int) int {
	if idx < 0 || idx >= len(m.Tabs) || len(m.Tabs) >= MaxTabs {
		return -1
	}
	src := m.Tabs[idx]

	dup := Tab{
		ID:         uuid.New().String()[:8],
		Name:       src.Name,
		QueryState: src.QueryState,
	}
	// Deep-copy slices to avoid shared backing arrays.
	dup.QueryState.SelectedProps = make([]string, len(src.QueryState.SelectedProps))
	copy(dup.QueryState.SelectedProps, src.QueryState.SelectedProps)
	dup.QueryState.Filters = make([]query.FilterRow, len(src.QueryState.Filters))
	copy(dup.QueryState.Filters, src.QueryState.Filters)

	// Insert after the source tab.
	newTabs := make([]Tab, 0, len(m.Tabs)+1)
	newTabs = append(newTabs, m.Tabs[:idx+1]...)
	newTabs = append(newTabs, dup)
	newTabs = append(newTabs, m.Tabs[idx+1:]...)
	m.Tabs = newTabs
	m.ActiveIdx = idx + 1
	return idx + 1
}

// MoveTabLeft swaps the tab at idx with the one before it.
func (m *Manager) MoveTabLeft(idx int) {
	if idx <= 0 || idx >= len(m.Tabs) {
		return
	}
	m.Tabs[idx], m.Tabs[idx-1] = m.Tabs[idx-1], m.Tabs[idx]
	if m.ActiveIdx == idx {
		m.ActiveIdx--
	} else if m.ActiveIdx == idx-1 {
		m.ActiveIdx++
	}
}

// MoveTabRight swaps the tab at idx with the one after it.
func (m *Manager) MoveTabRight(idx int) {
	if idx < 0 || idx >= len(m.Tabs)-1 {
		return
	}
	m.Tabs[idx], m.Tabs[idx+1] = m.Tabs[idx+1], m.Tabs[idx]
	if m.ActiveIdx == idx {
		m.ActiveIdx++
	} else if m.ActiveIdx == idx+1 {
		m.ActiveIdx--
	}
}

// ActiveTab returns a pointer to the currently active tab, or nil if no tabs exist.
func (m *Manager) ActiveTab() *Tab {
	if len(m.Tabs) == 0 || m.ActiveIdx < 0 || m.ActiveIdx >= len(m.Tabs) {
		return nil
	}
	return &m.Tabs[m.ActiveIdx]
}

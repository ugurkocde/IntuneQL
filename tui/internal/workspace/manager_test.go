package workspace

import (
	"strings"
	"testing"

	"github.com/ugurkocde/IntuneQL/internal/query"
)

func TestNewManager(t *testing.T) {
	m := NewManager()

	if len(m.Tabs) != 1 {
		t.Fatalf("NewManager() tabs = %d, want 1", len(m.Tabs))
	}
	if m.ActiveIdx != 0 {
		t.Errorf("NewManager() ActiveIdx = %d, want 0", m.ActiveIdx)
	}
	if m.Tabs[0].Name != "Tab 1" {
		t.Errorf("NewManager() tab name = %q, want %q", m.Tabs[0].Name, "Tab 1")
	}
	if m.Tabs[0].ID == "" {
		t.Error("NewManager() tab ID is empty")
	}
}

func TestNewTab(t *testing.T) {
	t.Run("creates tabs up to max", func(t *testing.T) {
		m := NewManager() // 1 tab
		for i := 1; i < MaxTabs; i++ {
			idx := m.NewTab()
			if idx != i {
				t.Fatalf("NewTab() = %d, want %d", idx, i)
			}
		}
		if len(m.Tabs) != MaxTabs {
			t.Fatalf("tab count = %d, want %d", len(m.Tabs), MaxTabs)
		}
	})

	t.Run("returns -1 at max", func(t *testing.T) {
		m := NewManager()
		for i := 1; i < MaxTabs; i++ {
			m.NewTab()
		}
		idx := m.NewTab()
		if idx != -1 {
			t.Errorf("NewTab() at max = %d, want -1", idx)
		}
		if len(m.Tabs) != MaxTabs {
			t.Errorf("tab count after rejected add = %d, want %d", len(m.Tabs), MaxTabs)
		}
	})

	t.Run("sets active index", func(t *testing.T) {
		m := NewManager()
		idx := m.NewTab()
		if m.ActiveIdx != idx {
			t.Errorf("ActiveIdx = %d, want %d", m.ActiveIdx, idx)
		}
	})

	t.Run("unique IDs", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		if m.Tabs[0].ID == m.Tabs[1].ID {
			t.Error("tabs have duplicate IDs")
		}
	})
}

func TestCloseTab(t *testing.T) {
	t.Run("close middle tab", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		m.NewTab()
		// 3 tabs: 0, 1, 2
		m.CloseTab(1)
		if len(m.Tabs) != 2 {
			t.Errorf("tab count = %d, want 2", len(m.Tabs))
		}
	})

	t.Run("close last tab adjusts ActiveIdx", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		m.NewTab()
		// ActiveIdx is 2 (last)
		m.CloseTab(2)
		if m.ActiveIdx != 1 {
			t.Errorf("ActiveIdx = %d, want 1", m.ActiveIdx)
		}
	})

	t.Run("close only tab creates new default", func(t *testing.T) {
		m := NewManager()
		id := m.Tabs[0].ID
		m.CloseTab(0)

		if len(m.Tabs) != 1 {
			t.Fatalf("tab count = %d, want 1", len(m.Tabs))
		}
		if m.Tabs[0].ID == id {
			t.Error("expected new tab with different ID after closing only tab")
		}
		if m.ActiveIdx != 0 {
			t.Errorf("ActiveIdx = %d, want 0", m.ActiveIdx)
		}
	})

	t.Run("out of bounds is no-op", func(t *testing.T) {
		m := NewManager()
		m.CloseTab(-1)
		m.CloseTab(5)
		if len(m.Tabs) != 1 {
			t.Errorf("tab count = %d, want 1", len(m.Tabs))
		}
	})

	t.Run("close before ActiveIdx decrements it", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		m.NewTab()
		// tabs: 0, 1, 2; ActiveIdx = 2
		m.CloseTab(0)
		// tabs: 0, 1; ActiveIdx should be 1
		if m.ActiveIdx != 1 {
			t.Errorf("ActiveIdx = %d, want 1", m.ActiveIdx)
		}
	})

	t.Run("close at ActiveIdx clamps", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		m.NewTab()
		m.ActiveIdx = 1
		m.CloseTab(1)
		// tabs: 0, 1 (originally 0 and 2); ActiveIdx should stay 1
		if m.ActiveIdx != 1 {
			t.Errorf("ActiveIdx = %d, want 1", m.ActiveIdx)
		}
	})
}

func TestNextTab(t *testing.T) {
	t.Run("wraps around", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		m.NewTab()
		// ActiveIdx = 2 (last)
		m.NextTab()
		if m.ActiveIdx != 0 {
			t.Errorf("ActiveIdx = %d, want 0", m.ActiveIdx)
		}
	})

	t.Run("advances", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		m.ActiveIdx = 0
		m.NextTab()
		if m.ActiveIdx != 1 {
			t.Errorf("ActiveIdx = %d, want 1", m.ActiveIdx)
		}
	})

	t.Run("single tab is no-op", func(t *testing.T) {
		m := NewManager()
		m.NextTab()
		if m.ActiveIdx != 0 {
			t.Errorf("ActiveIdx = %d, want 0", m.ActiveIdx)
		}
	})
}

func TestPrevTab(t *testing.T) {
	t.Run("wraps around", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		m.NewTab()
		m.ActiveIdx = 0
		m.PrevTab()
		if m.ActiveIdx != 2 {
			t.Errorf("ActiveIdx = %d, want 2", m.ActiveIdx)
		}
	})

	t.Run("goes back", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		m.ActiveIdx = 1
		m.PrevTab()
		if m.ActiveIdx != 0 {
			t.Errorf("ActiveIdx = %d, want 0", m.ActiveIdx)
		}
	})

	t.Run("single tab is no-op", func(t *testing.T) {
		m := NewManager()
		m.PrevTab()
		if m.ActiveIdx != 0 {
			t.Errorf("ActiveIdx = %d, want 0", m.ActiveIdx)
		}
	})
}

func TestRenameTab(t *testing.T) {
	t.Run("stores name", func(t *testing.T) {
		m := NewManager()
		m.RenameTab(0, "Devices")
		if m.Tabs[0].Name != "Devices" {
			t.Errorf("Name = %q, want %q", m.Tabs[0].Name, "Devices")
		}
	})

	t.Run("truncates at MaxTabNameLen", func(t *testing.T) {
		m := NewManager()
		long := strings.Repeat("a", MaxTabNameLen+10)
		m.RenameTab(0, long)
		if len(m.Tabs[0].Name) != MaxTabNameLen {
			t.Errorf("Name length = %d, want %d", len(m.Tabs[0].Name), MaxTabNameLen)
		}
		if m.Tabs[0].Name != long[:MaxTabNameLen] {
			t.Errorf("Name = %q, want %q", m.Tabs[0].Name, long[:MaxTabNameLen])
		}
	})

	t.Run("exact length is kept", func(t *testing.T) {
		m := NewManager()
		exact := strings.Repeat("b", MaxTabNameLen)
		m.RenameTab(0, exact)
		if m.Tabs[0].Name != exact {
			t.Errorf("Name = %q, want %q", m.Tabs[0].Name, exact)
		}
	})

	t.Run("out of bounds is no-op", func(t *testing.T) {
		m := NewManager()
		original := m.Tabs[0].Name
		m.RenameTab(-1, "bad")
		m.RenameTab(5, "bad")
		if m.Tabs[0].Name != original {
			t.Errorf("Name changed to %q, expected %q", m.Tabs[0].Name, original)
		}
	})
}

func TestCloseOtherTabs(t *testing.T) {
	t.Run("keeps specified tab", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		m.NewTab()
		keepID := m.Tabs[1].ID
		m.CloseOtherTabs(1)

		if len(m.Tabs) != 1 {
			t.Fatalf("tab count = %d, want 1", len(m.Tabs))
		}
		if m.Tabs[0].ID != keepID {
			t.Errorf("kept tab ID = %q, want %q", m.Tabs[0].ID, keepID)
		}
		if m.ActiveIdx != 0 {
			t.Errorf("ActiveIdx = %d, want 0", m.ActiveIdx)
		}
	})

	t.Run("out of bounds is no-op", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		m.CloseOtherTabs(-1)
		if len(m.Tabs) != 2 {
			t.Errorf("tab count = %d, want 2", len(m.Tabs))
		}
		m.CloseOtherTabs(5)
		if len(m.Tabs) != 2 {
			t.Errorf("tab count = %d, want 2", len(m.Tabs))
		}
	})
}

func TestDuplicateTab(t *testing.T) {
	t.Run("basic duplicate", func(t *testing.T) {
		m := NewManager()
		m.Tabs[0].Name = "Source"
		m.Tabs[0].QueryState.Resource = "managedDevices"
		m.Tabs[0].QueryState.SelectedProps = []string{"deviceName", "osVersion"}
		m.Tabs[0].QueryState.Filters = []query.FilterRow{
			{Property: "deviceName", Active: true},
		}

		idx := m.DuplicateTab(0)
		if idx != 1 {
			t.Fatalf("DuplicateTab() = %d, want 1", idx)
		}
		if len(m.Tabs) != 2 {
			t.Fatalf("tab count = %d, want 2", len(m.Tabs))
		}
	})

	t.Run("different ID", func(t *testing.T) {
		m := NewManager()
		m.DuplicateTab(0)
		if m.Tabs[0].ID == m.Tabs[1].ID {
			t.Error("duplicate has same ID as source")
		}
	})

	t.Run("inserted after source", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		m.NewTab()
		// tabs: 0, 1, 2
		id2 := m.Tabs[2].ID
		m.DuplicateTab(1)
		// tabs: 0, 1, dup, 2
		if len(m.Tabs) != 4 {
			t.Fatalf("tab count = %d, want 4", len(m.Tabs))
		}
		if m.Tabs[3].ID != id2 {
			t.Error("tab after duplicate is not the original tab 2")
		}
		if m.ActiveIdx != 2 {
			t.Errorf("ActiveIdx = %d, want 2", m.ActiveIdx)
		}
	})

	t.Run("deep copy SelectedProps", func(t *testing.T) {
		m := NewManager()
		m.Tabs[0].QueryState.SelectedProps = []string{"a", "b"}
		m.DuplicateTab(0)

		// Modify the duplicate's SelectedProps
		m.Tabs[1].QueryState.SelectedProps[0] = "modified"

		if m.Tabs[0].QueryState.SelectedProps[0] != "a" {
			t.Error("modifying duplicate's SelectedProps affected source")
		}
	})

	t.Run("deep copy Filters", func(t *testing.T) {
		m := NewManager()
		m.Tabs[0].QueryState.Filters = []query.FilterRow{
			{Property: "original", Active: true},
		}
		m.DuplicateTab(0)

		// Modify the duplicate's Filters
		m.Tabs[1].QueryState.Filters[0].Property = "modified"

		if m.Tabs[0].QueryState.Filters[0].Property != "original" {
			t.Error("modifying duplicate's Filters affected source")
		}
	})

	t.Run("returns -1 at max tabs", func(t *testing.T) {
		m := NewManager()
		for i := 1; i < MaxTabs; i++ {
			m.NewTab()
		}
		idx := m.DuplicateTab(0)
		if idx != -1 {
			t.Errorf("DuplicateTab() at max = %d, want -1", idx)
		}
	})

	t.Run("out of bounds returns -1", func(t *testing.T) {
		m := NewManager()
		if m.DuplicateTab(-1) != -1 {
			t.Error("DuplicateTab(-1) should return -1")
		}
		if m.DuplicateTab(5) != -1 {
			t.Error("DuplicateTab(5) should return -1")
		}
	})

	t.Run("copies scalar fields", func(t *testing.T) {
		m := NewManager()
		m.Tabs[0].QueryState.Resource = "managedDevices"
		m.Tabs[0].QueryState.Top = 50
		m.Tabs[0].QueryState.APIVersion = "v1.0"
		m.Tabs[0].Name = "Source"

		m.DuplicateTab(0)

		dup := m.Tabs[1]
		if dup.Name != "Source" {
			t.Errorf("dup Name = %q, want %q", dup.Name, "Source")
		}
		if dup.QueryState.Resource != "managedDevices" {
			t.Errorf("dup Resource = %q, want %q", dup.QueryState.Resource, "managedDevices")
		}
		if dup.QueryState.Top != 50 {
			t.Errorf("dup Top = %d, want 50", dup.QueryState.Top)
		}
		if dup.QueryState.APIVersion != "v1.0" {
			t.Errorf("dup APIVersion = %q, want %q", dup.QueryState.APIVersion, "v1.0")
		}
	})
}

func TestMoveTabLeft(t *testing.T) {
	t.Run("swaps tabs", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		id0 := m.Tabs[0].ID
		id1 := m.Tabs[1].ID

		m.MoveTabLeft(1)

		if m.Tabs[0].ID != id1 {
			t.Error("tab 0 should be original tab 1")
		}
		if m.Tabs[1].ID != id0 {
			t.Error("tab 1 should be original tab 0")
		}
	})

	t.Run("ActiveIdx follows active tab", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		m.ActiveIdx = 1
		m.MoveTabLeft(1)
		if m.ActiveIdx != 0 {
			t.Errorf("ActiveIdx = %d, want 0", m.ActiveIdx)
		}
	})

	t.Run("ActiveIdx follows displaced tab", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		m.ActiveIdx = 0 // active is at idx 0, moving idx 1 left
		m.MoveTabLeft(1)
		if m.ActiveIdx != 1 {
			t.Errorf("ActiveIdx = %d, want 1", m.ActiveIdx)
		}
	})

	t.Run("boundary is no-op", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		id0 := m.Tabs[0].ID
		m.MoveTabLeft(0) // already leftmost
		if m.Tabs[0].ID != id0 {
			t.Error("MoveTabLeft(0) should be no-op")
		}
	})

	t.Run("out of bounds is no-op", func(t *testing.T) {
		m := NewManager()
		m.MoveTabLeft(-1)
		m.MoveTabLeft(5)
		if len(m.Tabs) != 1 {
			t.Errorf("tab count = %d, want 1", len(m.Tabs))
		}
	})
}

func TestMoveTabRight(t *testing.T) {
	t.Run("swaps tabs", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		id0 := m.Tabs[0].ID
		id1 := m.Tabs[1].ID

		m.MoveTabRight(0)

		if m.Tabs[0].ID != id1 {
			t.Error("tab 0 should be original tab 1")
		}
		if m.Tabs[1].ID != id0 {
			t.Error("tab 1 should be original tab 0")
		}
	})

	t.Run("ActiveIdx follows active tab", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		m.ActiveIdx = 0
		m.MoveTabRight(0)
		if m.ActiveIdx != 1 {
			t.Errorf("ActiveIdx = %d, want 1", m.ActiveIdx)
		}
	})

	t.Run("ActiveIdx follows displaced tab", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		m.ActiveIdx = 1 // active is at idx 1, moving idx 0 right
		m.MoveTabRight(0)
		if m.ActiveIdx != 0 {
			t.Errorf("ActiveIdx = %d, want 0", m.ActiveIdx)
		}
	})

	t.Run("boundary is no-op", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		id1 := m.Tabs[1].ID
		m.MoveTabRight(1) // already rightmost
		if m.Tabs[1].ID != id1 {
			t.Error("MoveTabRight(last) should be no-op")
		}
	})

	t.Run("out of bounds is no-op", func(t *testing.T) {
		m := NewManager()
		m.MoveTabRight(-1)
		m.MoveTabRight(5)
		if len(m.Tabs) != 1 {
			t.Errorf("tab count = %d, want 1", len(m.Tabs))
		}
	})
}

func TestActiveTab(t *testing.T) {
	t.Run("returns correct tab", func(t *testing.T) {
		m := NewManager()
		m.NewTab()
		m.ActiveIdx = 0
		tab := m.ActiveTab()
		if tab == nil {
			t.Fatal("ActiveTab() returned nil")
		}
		if tab.ID != m.Tabs[0].ID {
			t.Errorf("ActiveTab().ID = %q, want %q", tab.ID, m.Tabs[0].ID)
		}
	})

	t.Run("returns pointer to actual tab", func(t *testing.T) {
		m := NewManager()
		tab := m.ActiveTab()
		tab.Name = "Modified"
		if m.Tabs[0].Name != "Modified" {
			t.Error("ActiveTab() did not return pointer to actual tab")
		}
	})

	t.Run("nil on empty tabs", func(t *testing.T) {
		m := &Manager{Tabs: []Tab{}, ActiveIdx: 0}
		if m.ActiveTab() != nil {
			t.Error("ActiveTab() should return nil for empty Tabs")
		}
	})

	t.Run("nil on out of range ActiveIdx", func(t *testing.T) {
		m := NewManager()
		m.ActiveIdx = 5
		if m.ActiveTab() != nil {
			t.Error("ActiveTab() should return nil when ActiveIdx is out of range")
		}
	})

	t.Run("nil on negative ActiveIdx", func(t *testing.T) {
		m := NewManager()
		m.ActiveIdx = -1
		if m.ActiveTab() != nil {
			t.Error("ActiveTab() should return nil when ActiveIdx is negative")
		}
	})
}

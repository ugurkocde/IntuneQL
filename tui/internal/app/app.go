package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/google/uuid"
	"github.com/ugurkocde/IntuneQL/internal/ai"
	"github.com/ugurkocde/IntuneQL/internal/graph"
	"github.com/ugurkocde/IntuneQL/internal/history"
	"github.com/ugurkocde/IntuneQL/internal/library"
	"github.com/ugurkocde/IntuneQL/internal/query"
	"github.com/ugurkocde/IntuneQL/internal/schema"
	"github.com/ugurkocde/IntuneQL/internal/ui"
	"github.com/ugurkocde/IntuneQL/internal/workspace"
)

// ---------------------------------------------------------------------------
// Custom tea.Msg types for inter-component communication
// ---------------------------------------------------------------------------

// QueryRunMsg is sent when a query execution completes.
type QueryRunMsg struct {
	Results []map[string]interface{}
	Error   error
	RunAt   time.Time
}

// AIQueryMsg is sent when an AI query generation completes.
type AIQueryMsg struct {
	State *query.State // nil if generation failed
	Error error
}

// AIAvailableMsg is sent after checking Ollama availability at startup.
type AIAvailableMsg struct {
	Available bool
}

// AuthCompleteMsg is sent when authentication completes.
type AuthCompleteMsg struct {
	State *graph.AuthState
	Error error
}

// StatusMsg sets a temporary message in the status bar.
type StatusMsg struct {
	Text  string
	Level string // "info", "success", "error", "warning"
}

// clearStatusMsg clears the transient status bar message after a delay.
type clearStatusMsg struct{ gen int }

// cancelCloseTabMsg cancels a pending Ctrl+W close-tab confirmation.
type cancelCloseTabMsg struct{ gen int }

// saveCompleteMsg is sent after a personal query is saved to disk.
type saveCompleteMsg struct{ name string }

// deleteCompleteMsg is sent after a personal query is deleted from disk.
type deleteCompleteMsg struct{}

// libraryLoadedMsg is sent when the library finishes loading from disk.
type libraryLoadedMsg struct {
	queries []library.SavedQuery
	err     error
}

// historyLoadedMsg is sent when the history finishes loading from disk.
type historyLoadedMsg struct {
	entries []history.Entry
	err     error
}

// saveWorkspaceMsg is sent internally after workspace save completes.
type saveWorkspaceMsg struct {
	err error
}

// updateAvailableMsg is sent when a newer version of IntuneQL is found.
type updateAvailableMsg struct {
	latestVersion string
}

// updateCompleteMsg is sent after an update attempt finishes.
type updateCompleteMsg struct {
	err error
}

// ---------------------------------------------------------------------------
// Model -- top-level Bubble Tea model
// ---------------------------------------------------------------------------

// Model is the top-level Bubble Tea model that wires all sub-components.
type Model struct {
	// Application state
	mode  AppMode
	focus FocusPane

	// Workspace / tab manager
	wm *workspace.Manager

	// UI sub-models
	layout ui.LayoutModel

	// Overlay state
	showResults bool

	// Dimensions
	width  int
	height int

	// Data dependencies
	schema   *schema.Schema
	auth     *graph.AuthState
	aiClient *ai.Client

	// AI state
	aiAvailable bool

	// Status message generation counter for timer race prevention.
	statusGen int

	// Ctrl+W close-tab confirmation state.
	closeTabPending bool
	closeTabGen     int

	// Auth modal overlay state.
	authInProgress bool
	authScopes     []string // configured scopes from config.json

	// Bulk action state.
	bulkSelectedRows []map[string]interface{}

	// Version info.
	version string
}

// New creates a new top-level application model.
func New(s *schema.Schema, aiClient *ai.Client, version string, authScopes []string) Model {
	// Attempt to restore workspace from disk; fall back to a fresh manager.
	wm, _ := workspace.LoadWorkspace()

	layout := ui.NewLayout()
	layout.Navigator = ui.NewNavigator(s)
	ui.SetAppVersion(version)

	// Initialize sidebar.
	layout.Sidebar.SetVersion(version)
	layout.Sidebar.SetActiveMode(ui.SidebarQuery)
	layout.CmdLine.SetHint(":run  :copy  :signin  :signout  :clearcache  :help  :q")

	m := Model{
		mode:       ModeQuery,
		focus:      FocusSidebar,
		schema:     s,
		wm:         wm,
		aiClient:   aiClient,
		authScopes: authScopes,
		layout:     layout,
		version:    version,
	}

	m.syncTabsToLayout()
	m.applyFocus()

	// Load cached auth state (from PowerShell wrapper or previous session)
	m.auth = graph.LoadAuthState()
	if m.auth != nil && m.auth.IsConnected {
		m.layout.StatusBar.SetAuthState(ui.AuthConnected)
		m.layout.StatusBar.SetAuthUser(m.auth.UserUPN)
		m.layout.Sidebar.SetAuthUser(m.auth.UserUPN)
	}

	return m
}

// Init initializes the model.
func (m Model) Init() tea.Cmd {
	var cmds []tea.Cmd
	if m.aiClient != nil {
		cmds = append(cmds, checkAIAvailability(m.aiClient))
	}
	// Check for updates in background (non-blocking).
	ver := m.version
	cmds = append(cmds, func() tea.Msg {
		latest := graph.CheckForUpdate(ver)
		if latest != "" {
			return updateAvailableMsg{latestVersion: latest}
		}
		return nil
	})
	return tea.Batch(cmds...)
}

// checkAIAvailability pings Ollama in the background.
func checkAIAvailability(client *ai.Client) tea.Cmd {
	return func() tea.Msg {
		return AIAvailableMsg{Available: client.IsAvailable()}
	}
}

// ---------------------------------------------------------------------------
// Update -- routes all messages
// ---------------------------------------------------------------------------

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.layout.Width = msg.Width
		m.layout.Height = msg.Height
		m.propagateSize()
		return m, nil

	case tea.MouseClickMsg:
		mouse := msg.Mouse()
		if msg.Button == tea.MouseLeft {
			if mouse.Y == 0 {
				// Click on the tab bar.
				idx, hitNewTab := m.tabBarHitAtX(mouse.X)
				if hitNewTab {
					if m.wm.NewTab() == -1 {
						m.layout.StatusBar.SetMessage("Max tabs reached (8)", "warning")
					} else {
						m.syncTabsToLayout()
						m.loadActiveTabIntoUI()
					}
				} else if idx >= 0 && idx < len(m.wm.Tabs) && idx != m.wm.ActiveIdx {
					m.wm.ActiveIdx = idx
					m.syncTabsToLayout()
					m.loadActiveTabIntoUI()
				}
			} else {
				// Check for divider drag.
				m.layout.HandleMousePress(mouse.X, mouse.Y)
			}
		}
		return m, nil

	case tea.MouseMotionMsg:
		mouse := msg.Mouse()
		if m.layout.Dragging != ui.DragNone {
			m.layout.HandleMouseDrag(mouse.X)
		} else {
			m.layout.HandleMouseMove(mouse.X, mouse.Y)
		}
		return m, nil

	case tea.MouseReleaseMsg:
		if m.layout.Dragging != ui.DragNone {
			m.layout.HandleMouseRelease()
		}
		return m, nil

	case updateAvailableMsg:
		return m, func() tea.Msg {
			return StatusMsg{
				Text:  "Update available: v" + msg.latestVersion + " (run :update)",
				Level: "info",
			}
		}

	case updateCompleteMsg:
		if msg.err != nil {
			return m, func() tea.Msg {
				return StatusMsg{Text: "Update failed: " + msg.err.Error(), Level: "error"}
			}
		}
		return m, func() tea.Msg {
			return StatusMsg{Text: "Update complete. Restart IntuneQL to use the new version.", Level: "success"}
		}

	case AIAvailableMsg:
		m.aiAvailable = msg.Available
		if msg.Available {
			m.layout.StatusBar.SetAIState(ui.AIIdle)
		}
		return m, nil

	case AIQueryMsg:
		if msg.Error != nil {
			m.layout.AIBar.SetError(msg.Error.Error())
			m.layout.StatusBar.SetAIState(ui.AIIdle)
			return m, nil
		}
		if msg.State != nil {
			tab := m.wm.ActiveTab()
			if tab != nil {
				tab.QueryState = *msg.State
				tab.Name = msg.State.Resource
				m.syncTabsToLayout()

				resource := m.schema.FindResource(msg.State.Resource)
				if resource != nil {
					m.layout.Builder.SetResource(resource)
					m.layout.Builder.SetState(*msg.State)
					m.layout.Output.SetResource(resource)
					m.layout.Output.SetState(*msg.State)
					m.layout.StatusBar.SetResource(resource.DisplayName)
				}
			}
			m.layout.AIBar.SetSuccess()
			m.layout.StatusBar.SetAIState(ui.AILoaded)
		}
		return m, nil

	case ui.AIQueryResultMsg:
		// Forward to aibar sub-model
		var cmd tea.Cmd
		m.layout.AIBar, cmd = m.layout.AIBar.Update(msg)
		return m, cmd

	case AuthCompleteMsg:
		m.authInProgress = false
		if msg.Error != nil {
			m.layout.StatusBar.SetAuthState(ui.AuthDisconnected)
			m.layout.Sidebar.SetAuthUser("")
			return m, func() tea.Msg {
				return StatusMsg{Text: "Authentication failed. Run a query to retry.", Level: "error"}
			}
		}
		m.auth = msg.State
		m.layout.StatusBar.SetAuthState(ui.AuthConnected)
		m.layout.StatusBar.SetAuthUser(msg.State.UserUPN)
		m.layout.Sidebar.SetAuthUser(msg.State.UserUPN)
		return m, nil

	case QueryRunMsg:
		if msg.Error != nil {
			errStr := msg.Error.Error()
			// Detect expired/invalid token and trigger re-authentication.
			if strings.Contains(errStr, "401") || strings.Contains(errStr, "InvalidAuthenticationToken") || strings.Contains(errStr, "ExpiredToken") {
				m.auth = nil
				m.layout.StatusBar.SetAuthState(ui.AuthDisconnected)
				m.layout.Sidebar.SetAuthUser("")
				return m, func() tea.Msg {
					return StatusMsg{Text: "Token expired. Run the query again to re-authenticate.", Level: "warning"}
				}
			}
			return m, func() tea.Msg {
				return StatusMsg{Text: "Query failed: " + errStr, Level: "error"}
			}
		}
		m.layout.StatusBar.ClearMessage()
		tab := m.wm.ActiveTab()
		var cmds []tea.Cmd
		if tab != nil {
			tab.Results = msg.Results
			tab.ResultsAt = msg.RunAt

			m.layout.Results.SetResults(msg.Results, tab.QueryState.SelectedProps)
			m.layout.Results.SetResource(tab.Name)
			m.layout.Results.SetRunAt(msg.RunAt)
			m.showResults = true

			// Auto-record to history.
			entry := history.Entry{
				ID:         uuid.New().String()[:8],
				Resource:   tab.QueryState.Resource,
				QueryState: tab.QueryState,
				RowCount:   len(msg.Results),
				ExecutedAt: msg.RunAt,
			}
			cmds = append(cmds, history.AppendEntry(entry))
		}
		if len(cmds) > 0 {
			return m, tea.Batch(cmds...)
		}
		return m, nil

	// --- UI sub-model messages ---

	case ui.ResourceSelectedMsg:
		tab := m.wm.ActiveTab()
		if tab != nil {
			tab.QueryState.Resource = msg.Resource.ID
			tab.Name = msg.Resource.DisplayName
			tab.QueryState.SelectedProps = nil
			tab.QueryState.Filters = nil
			tab.QueryState.APIVersion = msg.Resource.ApiVersion
			m.syncTabsToLayout()
		}
		m.layout.Builder.SetResource(msg.Resource)
		m.layout.Output.SetResource(msg.Resource)
		m.layout.Output.SetState(m.layout.Builder.GetState())
		m.layout.StatusBar.SetResource(msg.Resource.DisplayName)
		m.focus = FocusBuilder
		m.applyFocus()
		return m, nil

	case ui.QueryStateChangedMsg:
		tab := m.wm.ActiveTab()
		if tab != nil {
			tab.QueryState = msg.State
		}
		m.layout.Output.SetState(msg.State)
		m.layout.StatusBar.SetPropCount(len(msg.State.SelectedProps))
		m.layout.StatusBar.SetFilterCount(len(msg.State.Filters))
		return m, nil

	case ui.SavePersonalQueryMsg:
		tab := m.wm.ActiveTab()
		if tab == nil {
			return m, nil
		}
		name := tab.Name
		if name == "" {
			name = msg.State.Resource
		}
		sq := library.SavedQuery{
			Name:      name,
			Category:  "Personal",
			State:     msg.State,
			CreatedAt: time.Now().Format("2006-01-02 15:04"),
		}
		return m, func() tea.Msg {
			if err := library.SavePersonalQuery(sq); err != nil {
				return StatusMsg{Text: "Save failed: " + err.Error(), Level: "error"}
			}
			return saveCompleteMsg{name: name}
		}

	case ui.AIQuerySubmitMsg:
		if m.aiClient == nil || !m.aiAvailable {
			m.layout.AIBar.SetError("Ollama not detected at " + ollamaEndpoint(m.aiClient))
			return m, nil
		}
		m.layout.AIBar.SetLoading(true)
		m.layout.StatusBar.SetAIState(ui.AIThinking)
		return m, m.generateAIQuery(msg.Text)

	case ui.AIBarCloseMsg:
		// AI bar closed itself; nothing to do
		return m, nil

	case ui.ResultsCloseMsg:
		m.showResults = false
		return m, nil

	case ui.ResultsActionMsg:
		tab := m.wm.ActiveTab()
		if tab == nil {
			return m, nil
		}
		resource := m.schema.FindResource(tab.QueryState.Resource)
		if resource == nil || len(resource.Actions) == 0 {
			return m, func() tea.Msg {
				return StatusMsg{Text: "No actions available for this resource", Level: "warning"}
			}
		}
		deviceID := ""
		deviceName := ""
		if id, ok := msg.SelectedRow["id"]; ok {
			deviceID = fmt.Sprintf("%v", id)
		}
		if name, ok := msg.SelectedRow["deviceName"]; ok {
			deviceName = fmt.Sprintf("%v", name)
		}
		if deviceID == "" {
			return m, func() tea.Msg {
				return StatusMsg{Text: "No device ID in selected row", Level: "error"}
			}
		}
		m.bulkSelectedRows = nil
		m.layout.ActionPicker.Open(resource.Actions, deviceID, deviceName)
		return m, nil

	case ui.ResultsBulkActionMsg:
		tab := m.wm.ActiveTab()
		if tab == nil {
			return m, nil
		}
		resource := m.schema.FindResource(tab.QueryState.Resource)
		if resource == nil || len(resource.Actions) == 0 {
			return m, func() tea.Msg {
				return StatusMsg{Text: "No actions available for this resource", Level: "warning"}
			}
		}
		m.bulkSelectedRows = msg.SelectedRows
		deviceID := ""
		if id, ok := msg.SelectedRows[0]["id"]; ok {
			deviceID = fmt.Sprintf("%v", id)
		}
		m.layout.ActionPicker.Open(resource.Actions, deviceID, fmt.Sprintf("%d devices", len(msg.SelectedRows)))
		return m, nil

	case ui.ActionConfirmedMsg:
		if m.auth == nil || !m.auth.IsConnected {
			m.bulkSelectedRows = nil
			return m, func() tea.Msg {
				return StatusMsg{Text: "Not authenticated. Run a query first.", Level: "error"}
			}
		}
		if len(m.bulkSelectedRows) > 1 {
			rows := m.bulkSelectedRows
			m.bulkSelectedRows = nil
			return m, m.executeBulkAction(msg.ActionID, rows)
		}
		m.bulkSelectedRows = nil
		return m, m.executeAction(msg.ActionID, msg.DeviceID, msg.DeviceName)

	case ui.ActionCompleteMsg:
		if msg.Error != nil {
			return m, func() tea.Msg {
				return StatusMsg{Text: fmt.Sprintf("Action failed on %s: %s", msg.DeviceName, msg.Error), Level: "error"}
			}
		}
		return m, func() tea.Msg {
			return StatusMsg{Text: fmt.Sprintf("Action completed on %s", msg.DeviceName), Level: "success"}
		}

	case ui.BulkActionCompleteMsg:
		m.layout.BulkProgress.Close()
		m.layout.Results.ClearSelection()
		if msg.Failed > 0 {
			return m, func() tea.Msg {
				return StatusMsg{
					Text:  fmt.Sprintf("Bulk action: %d succeeded, %d failed", msg.Succeeded, msg.Failed),
					Level: "warning",
				}
			}
		}
		return m, func() tea.Msg {
			return StatusMsg{
				Text:  fmt.Sprintf("Bulk action completed on %d devices", msg.Succeeded),
				Level: "success",
			}
		}

	case ui.ResultsExportMsg:
		m.layout.Export.SetActive(true)
		return m, nil

	case ui.RowDetailMsg:
		m.layout.RowDetail.SetData(msg.Row, msg.Props)
		m.layout.RowDetail.SetActive(true)
		return m, nil

	case ui.RowDetailCloseMsg:
		m.layout.RowDetail.SetActive(false)
		return m, nil

	case ui.ExportChosenMsg:
		m.layout.Export.SetActive(false)
		tab := m.wm.ActiveTab()
		if tab == nil || len(tab.Results) == 0 {
			return m, func() tea.Msg {
				return StatusMsg{Text: "No results to export", Level: "warning"}
			}
		}
		results := tab.Results
		qs := tab.QueryState
		props := qs.SelectedProps
		switch msg.Format {
		case ui.ExportCSV:
			return m, func() tea.Msg {
				path, err := query.ExportCSV(results, props)
				if err != nil {
					return StatusMsg{Text: "CSV export failed: " + err.Error(), Level: "error"}
				}
				return StatusMsg{Text: "Exported to " + path, Level: "success"}
			}
		case ui.ExportJSON:
			return m, func() tea.Msg {
				path, err := query.ExportJSON(results)
				if err != nil {
					return StatusMsg{Text: "JSON export failed: " + err.Error(), Level: "error"}
				}
				return StatusMsg{Text: "Exported to " + path, Level: "success"}
			}
		case ui.ExportPowerShell:
			return m, func() tea.Msg {
				if err := query.ExportPowerShell(qs); err != nil {
					return StatusMsg{Text: "PowerShell copy failed: " + err.Error(), Level: "error"}
				}
				return StatusMsg{Text: "PowerShell snippet copied to clipboard", Level: "success"}
			}
		case ui.ExportCURL:
			return m, func() tea.Msg {
				if err := query.ExportCURL(qs); err != nil {
					return StatusMsg{Text: "cURL copy failed: " + err.Error(), Level: "error"}
				}
				return StatusMsg{Text: "cURL command copied to clipboard", Level: "success"}
			}
		case ui.ExportRawURL:
			return m, func() tea.Msg {
				if err := query.ExportRawURL(qs); err != nil {
					return StatusMsg{Text: "URL copy failed: " + err.Error(), Level: "error"}
				}
				return StatusMsg{Text: "Raw URL copied to clipboard", Level: "success"}
			}
		}
		return m, nil

	case ui.ExportCancelMsg:
		m.layout.Export.SetActive(false)
		return m, nil

	case ui.LibraryLoadMsg:
		resource := m.schema.FindResource(msg.Query.State.Resource)
		if resource != nil {
			// Populate endpoint from schema so BuildURL uses the correct path.
			qs := msg.Query.State
			qs.Endpoint = resource.Endpoint
			if qs.APIVersion == "" {
				qs.APIVersion = resource.ApiVersion
			}

			m.layout.Builder.SetResource(resource)
			m.layout.Builder.SetState(qs)
			m.layout.Output.SetResource(resource)
			m.layout.Output.SetState(qs)
			m.layout.StatusBar.SetResource(resource.DisplayName)

			tab := m.wm.ActiveTab()
			if tab != nil {
				tab.QueryState = qs
				tab.Name = msg.Query.Name
				m.syncTabsToLayout()
			}
		}
		setMode(&m, ModeQuery)
		return m, nil

	case ui.LibraryRunMsg:
		resource := m.schema.FindResource(msg.Query.State.Resource)
		if resource != nil {
			// Populate endpoint from schema so BuildURL uses the correct path.
			qs := msg.Query.State
			qs.Endpoint = resource.Endpoint
			if qs.APIVersion == "" {
				qs.APIVersion = resource.ApiVersion
			}

			m.layout.Builder.SetResource(resource)
			m.layout.Builder.SetState(qs)
			m.layout.Output.SetResource(resource)
			m.layout.Output.SetState(qs)

			tab := m.wm.ActiveTab()
			if tab != nil {
				tab.QueryState = qs
				tab.Name = msg.Query.Name
				m.syncTabsToLayout()
			}
		}
		setMode(&m, ModeQuery)
		return m.runCurrentQuery()

	case ui.LibraryDeleteMsg:
		queryID := msg.QueryID
		return m, func() tea.Msg {
			if err := library.DeletePersonalQuery(queryID); err != nil {
				return StatusMsg{Text: "Delete failed: " + err.Error(), Level: "error"}
			}
			return deleteCompleteMsg{}
		}

	case ui.LibraryStatusMsg:
		return m, func() tea.Msg {
			return StatusMsg{Text: msg.Text, Level: msg.Level}
		}

	case ui.WorkspaceSelectMsg:
		if msg.Index >= 0 && msg.Index < len(m.wm.Tabs) {
			m.wm.ActiveIdx = msg.Index
			m.syncTabsToLayout()
			m.loadActiveTabIntoUI()
		}
		return m, nil

	case ui.WorkspaceNewTabMsg:
		m.wm.NewTab()
		m.syncTabsToLayout()
		m.loadActiveTabIntoUI()
		return m, nil

	case ui.WorkspaceCloseTabMsg:
		m.wm.CloseTab(msg.Index)
		m.syncTabsToLayout()
		m.loadActiveTabIntoUI()
		return m, nil

	case ui.WorkspaceRenameMsg:
		m.wm.RenameTab(msg.Index, msg.NewName)
		m.syncTabsToLayout()
		return m, nil

	case ui.TabMenuActionMsg:
		m.layout.TabMenu.SetActive(false)
		switch msg.Action {
		case ui.TabMenuRename:
			setMode(&m, ModeWorkspace)
			m.syncTabsToLayout()
			cmd := m.layout.Workspace.StartRename()
			return m, cmd
		case ui.TabMenuClose:
			m.wm.CloseTab(m.wm.ActiveIdx)
			m.syncTabsToLayout()
			m.loadActiveTabIntoUI()
		case ui.TabMenuCloseOthers:
			m.wm.CloseOtherTabs(m.wm.ActiveIdx)
			m.syncTabsToLayout()
			m.loadActiveTabIntoUI()
			m.layout.StatusBar.SetMessage("Closed other tabs", "info")
		case ui.TabMenuDuplicate:
			newIdx := m.wm.DuplicateTab(m.wm.ActiveIdx)
			if newIdx == -1 {
				m.layout.StatusBar.SetMessage("Max tabs reached (8)", "warning")
			} else {
				m.syncTabsToLayout()
				m.loadActiveTabIntoUI()
				m.layout.StatusBar.SetMessage("Tab duplicated", "success")
			}
		case ui.TabMenuNew:
			if m.wm.NewTab() == -1 {
				m.layout.StatusBar.SetMessage("Max tabs reached (8)", "warning")
			} else {
				m.syncTabsToLayout()
				m.loadActiveTabIntoUI()
			}
		case ui.TabMenuMoveLeft:
			m.wm.MoveTabLeft(m.wm.ActiveIdx)
			m.syncTabsToLayout()
		case ui.TabMenuMoveRight:
			m.wm.MoveTabRight(m.wm.ActiveIdx)
			m.syncTabsToLayout()
		}
		return m, nil

	case ui.TabMenuCancelMsg:
		m.layout.TabMenu.SetActive(false)
		return m, nil

	case ui.OutputCopiedMsg:
		return m, func() tea.Msg {
			return StatusMsg{Text: msg.Text, Level: "success"}
		}

	case ui.CmdLineSubmitMsg:
		cmd := strings.TrimSpace(msg.Command)
		switch cmd {
		case "q", "quit":
			return m, tea.Batch(m.saveAndQuit(), tea.Quit)
		case "help":
			m.layout.Help.Toggle()
			return m, nil
		case "run":
			return m.runCurrentQuery()
		case "c", "copy", "copyurl":
			tab := m.wm.ActiveTab()
			if tab != nil && tab.QueryState.Resource != "" {
				url := tab.QueryState.BuildURL()
				_ = query.CopyToClipboard(url)
				return m, func() tea.Msg {
					return StatusMsg{Text: "URL copied to clipboard", Level: "success"}
				}
			}
			return m, func() tea.Msg {
				return StatusMsg{Text: "No query to copy", Level: "warning"}
			}
		case "p", "ps", "copyps", "copypowershell":
			tab := m.wm.ActiveTab()
			if tab != nil && tab.QueryState.Resource != "" {
				if err := query.ExportPowerShell(tab.QueryState); err != nil {
					return m, func() tea.Msg {
						return StatusMsg{Text: "Copy failed: " + err.Error(), Level: "error"}
					}
				}
				return m, func() tea.Msg {
					return StatusMsg{Text: "PowerShell snippet copied to clipboard", Level: "success"}
				}
			}
			return m, func() tea.Msg {
				return StatusMsg{Text: "No query to copy", Level: "warning"}
			}
		case "signin", "login", "connect":
			if m.auth != nil && m.auth.IsConnected {
				return m, func() tea.Msg {
					return StatusMsg{Text: "Already signed in as " + m.auth.UserUPN, Level: "info"}
				}
			}
			m.layout.StatusBar.SetAuthState(ui.AuthConnecting)
			m.authInProgress = true
			return m, m.authenticate(m.authScopes)
		case "signout", "logout", "disconnect":
			graph.SignOut()
			m.auth = nil
			m.layout.StatusBar.SetAuthState(ui.AuthDisconnected)
			m.layout.StatusBar.SetAuthUser("")
			m.layout.Sidebar.SetAuthUser("")
			return m, func() tea.Msg {
				return StatusMsg{Text: "Signed out successfully.", Level: "info"}
			}
		case "update":
			// Suspend TUI, run Update-Module, resume.
			cmd := graph.RunUpdate()
			return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
				return updateCompleteMsg{err: err}
			})
		case "clearcache":
			dir, err := graph.ClearCache()
			m.auth = nil
			m.layout.StatusBar.SetAuthState(ui.AuthDisconnected)
			m.layout.StatusBar.SetAuthUser("")
			m.layout.Sidebar.SetAuthUser("")
			m.layout.History.SetEntries(nil)
			// Reset workspace to a single fresh tab.
			m.wm = workspace.NewManager()
			m.syncTabsToLayout()
			m.loadActiveTabIntoUI()
			m.showResults = false
			if err != nil {
				return m, func() tea.Msg {
					return StatusMsg{Text: "Cache clear failed: " + err.Error(), Level: "error"}
				}
			}
			return m, func() tea.Msg {
				return StatusMsg{Text: "Cache cleared: " + dir, Level: "info"}
			}
		default:
			if cmd != "" {
				return m, func() tea.Msg {
					return StatusMsg{Text: "Unknown command: " + cmd, Level: "warning"}
				}
			}
			return m, nil
		}

	case ui.CmdLineCancelMsg:
		return m, nil

	case saveWorkspaceMsg:
		// Workspace saved; nothing to do.
		return m, nil

	case saveCompleteMsg:
		m.statusGen++
		gen := m.statusGen
		m.layout.StatusBar.SetMessage("Query saved: "+msg.name, "success")
		return m, tea.Batch(
			m.loadLibrary(),
			tea.Tick(3*time.Second, func(time.Time) tea.Msg {
				return clearStatusMsg{gen: gen}
			}),
		)

	case deleteCompleteMsg:
		m.statusGen++
		gen := m.statusGen
		m.layout.StatusBar.SetMessage("Query deleted", "success")
		return m, tea.Batch(
			m.loadLibrary(),
			tea.Tick(3*time.Second, func(time.Time) tea.Msg {
				return clearStatusMsg{gen: gen}
			}),
		)

	case libraryLoadedMsg:
		if msg.err != nil {
			return m, func() tea.Msg {
				return StatusMsg{Text: "Library load failed: " + msg.err.Error(), Level: "error"}
			}
		}
		uiQueries := convertLibraryQueries(msg.queries)
		m.layout.Library.SetQueries(uiQueries)
		return m, nil

	case historyLoadedMsg:
		if msg.err != nil {
			return m, func() tea.Msg {
				return StatusMsg{Text: "History load failed: " + msg.err.Error(), Level: "error"}
			}
		}
		m.layout.History.SetEntries(msg.entries)
		return m, nil

	case history.HistoryUpdatedMsg:
		if msg.Error != nil {
			return m, func() tea.Msg {
				return StatusMsg{Text: "History save failed: " + msg.Error.Error(), Level: "error"}
			}
		}
		return m, nil

	case ui.HistoryLoadMsg:
		resource := m.schema.FindResource(msg.Resource)
		if resource != nil {
			qs := msg.State
			qs.Endpoint = resource.Endpoint
			if qs.APIVersion == "" {
				qs.APIVersion = resource.ApiVersion
			}
			m.layout.Builder.SetResource(resource)
			m.layout.Builder.SetState(qs)
			m.layout.Output.SetResource(resource)
			m.layout.Output.SetState(qs)
			m.layout.StatusBar.SetResource(resource.DisplayName)
			tab := m.wm.ActiveTab()
			if tab != nil {
				tab.QueryState = qs
				tab.Name = resource.DisplayName
				m.syncTabsToLayout()
			}
		}
		setMode(&m, ModeQuery)
		return m, nil

	case ui.HistoryRunMsg:
		resource := m.schema.FindResource(msg.Resource)
		if resource != nil {
			qs := msg.State
			qs.Endpoint = resource.Endpoint
			if qs.APIVersion == "" {
				qs.APIVersion = resource.ApiVersion
			}
			m.layout.Builder.SetResource(resource)
			m.layout.Builder.SetState(qs)
			m.layout.Output.SetResource(resource)
			m.layout.Output.SetState(qs)
			tab := m.wm.ActiveTab()
			if tab != nil {
				tab.QueryState = qs
				tab.Name = resource.DisplayName
				m.syncTabsToLayout()
			}
		}
		setMode(&m, ModeQuery)
		return m.runCurrentQuery()

	case ui.HistoryDeleteMsg:
		return m, tea.Batch(
			history.DeleteEntry(msg.ID),
			m.loadHistory(),
		)

	case StatusMsg:
		m.statusGen++
		gen := m.statusGen
		m.layout.StatusBar.SetMessage(msg.Text, msg.Level)
		timeout := 2 * time.Second
		if msg.Level == "error" || msg.Level == "warning" {
			timeout = 5 * time.Second
		}
		return m, tea.Tick(timeout, func(time.Time) tea.Msg {
			return clearStatusMsg{gen: gen}
		})

	case clearStatusMsg:
		if msg.gen == m.statusGen {
			m.layout.StatusBar.ClearMessage()
		}
		return m, nil

	case cancelCloseTabMsg:
		if msg.gen == m.closeTabGen {
			m.closeTabPending = false
		}
		return m, nil

	case tea.KeyPressMsg:
		return m.handleKeyMsg(msg)
	}

	return m, nil
}

// ---------------------------------------------------------------------------
// Key handling
// ---------------------------------------------------------------------------

func (m Model) handleKeyMsg(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Command line captures all input when active.
	if m.layout.CmdLine.IsActive() {
		var cmd tea.Cmd
		m.layout.CmdLine, cmd = m.layout.CmdLine.Update(msg)
		return m, cmd
	}

	// AI bar captures all input when active.
	if m.layout.AIBar.IsActive() {
		var cmd tea.Cmd
		m.layout.AIBar, cmd = m.layout.AIBar.Update(msg)
		return m, cmd
	}

	// Row detail modal captures input when active.
	if m.layout.RowDetail.IsActive() {
		var cmd tea.Cmd
		m.layout.RowDetail, cmd = m.layout.RowDetail.Update(msg)
		return m, cmd
	}

	// Action picker captures input when active.
	if m.layout.ActionPicker.IsActive() {
		var cmd tea.Cmd
		m.layout.ActionPicker, cmd = m.layout.ActionPicker.Update(msg)
		return m, cmd
	}

	// Export modal captures input when active.
	if m.layout.Export.IsActive() {
		var cmd tea.Cmd
		m.layout.Export, cmd = m.layout.Export.Update(msg)
		return m, cmd
	}

	// Tab menu captures input when active.
	if m.layout.TabMenu.IsActive() {
		var cmd tea.Cmd
		m.layout.TabMenu, cmd = m.layout.TabMenu.Update(msg)
		return m, cmd
	}

	// Results overlay captures most keys.
	if m.showResults {
		return m.handleResultsKey(msg, key)
	}

	// Help overlay.
	if m.layout.Help.IsActive() {
		var cmd tea.Cmd
		m.layout.Help, cmd = m.layout.Help.Update(msg)
		return m, cmd
	}

	// Any key resets close-tab confirmation.
	if m.closeTabPending && key != KeyCtrlW {
		m.closeTabPending = false
	}

	// Global keys.
	switch key {
	case KeyCtrlC:
		return m, tea.Batch(m.saveAndQuit(), tea.Quit)

	case KeyEsc:
		// Let library handle Esc first when filtering is active.
		if m.mode == ModeLibrary && m.layout.Library.IsFiltering() {
			return m.handleLibraryModeKey(msg)
		}
		// Let history handle Esc when filtering.
		if m.mode == ModeHistory && m.layout.History.IsFiltering() {
			return m.handleHistoryModeKey(msg)
		}
		// Back navigation: content pane -> sidebar -> default mode (Query).
		if m.focus != FocusSidebar {
			m.focus = FocusSidebar
			m.applyFocus()
			return m, nil
		}
		if m.mode != ModeQuery {
			setMode(&m, ModeQuery)
			return m, nil
		}

	case KeyF1:
		setMode(&m, ModeQuery)
		return m, nil

	case KeyF2:
		setMode(&m, ModeLibrary)
		return m, m.loadLibrary()

	case KeyF3:
		setMode(&m, ModeWorkspace)
		m.syncTabsToLayout()
		return m, nil

	case KeyF4:
		setMode(&m, ModeHistory)
		return m, m.loadHistory()

	case KeyF5:
		return m.runCurrentQuery()

	case KeyCtrlK:
		// AI feature coming soon -- show message instead
		m.statusGen++
		gen := m.statusGen
		m.layout.StatusBar.SetMessage("AI Query is coming soon", "info")
		return m, tea.Tick(3*time.Second, func(time.Time) tea.Msg {
			return clearStatusMsg{gen: gen}
		})

	case KeyCtrlP:
		tab := m.wm.ActiveTab()
		tabName := "Tab"
		if tab != nil {
			tabName = tab.Name
		}
		m.layout.TabMenu.SetTabName(tabName)
		m.layout.TabMenu.SetActive(true)
		return m, nil

	case KeyCtrlT:
		m.wm.NewTab()
		m.syncTabsToLayout()
		m.loadActiveTabIntoUI()
		return m, nil

	case KeyCtrlW:
		if m.closeTabPending {
			m.closeTabPending = false
			m.wm.CloseTab(m.wm.ActiveIdx)
			m.syncTabsToLayout()
			m.loadActiveTabIntoUI()
			return m, nil
		}
		m.closeTabPending = true
		m.closeTabGen++
		gen := m.closeTabGen
		return m, tea.Batch(
			func() tea.Msg {
				return StatusMsg{Text: "Press Ctrl+W again to close tab", Level: "warning"}
			},
			tea.Tick(2*time.Second, func(time.Time) tea.Msg {
				return cancelCloseTabMsg{gen: gen}
			}),
		)

	case KeyShiftTab:
		m.cycleFocusReverse()
		return m, nil

	case KeyCtrlTab:
		m.wm.NextTab()
		m.syncTabsToLayout()
		m.loadActiveTabIntoUI()
		return m, nil

	case KeyCtrlShiftTab:
		m.wm.PrevTab()
		m.syncTabsToLayout()
		m.loadActiveTabIntoUI()
		return m, nil

	case KeyAltBracketRight:
		m.wm.NextTab()
		m.syncTabsToLayout()
		m.loadActiveTabIntoUI()
		return m, nil

	case KeyAltBracketLeft:
		m.wm.PrevTab()
		m.syncTabsToLayout()
		m.loadActiveTabIntoUI()
		return m, nil

	case KeyCtrl1:
		m.switchToTabN(0)
		return m, nil
	case KeyCtrl2:
		m.switchToTabN(1)
		return m, nil
	case KeyCtrl3:
		m.switchToTabN(2)
		return m, nil
	case KeyCtrl4:
		m.switchToTabN(3)
		return m, nil
	case KeyCtrl5:
		m.switchToTabN(4)
		return m, nil
	case KeyCtrl6:
		m.switchToTabN(5)
		return m, nil
	case KeyCtrl7:
		m.switchToTabN(6)
		return m, nil
	case KeyCtrl8:
		m.switchToTabN(7)
		return m, nil

	case KeyHelp:
		m.layout.Help.Toggle()
		return m, nil

	case KeyColon:
		cmd := m.layout.CmdLine.Activate()
		return m, cmd

	case KeyTab:
		// In Library/Workspace mode, Tab is used by the sub-model when sidebar is focused.
		// Let it fall through to mode-specific handling.
		if m.mode == ModeQuery {
			m.cycleFocus()
			return m, nil
		}
		// For Library/Workspace: if sidebar focused, let the sub-model handle Tab.
		// If content focused, move to sidebar.
		if m.focus != FocusSidebar {
			m.focus = FocusSidebar
			m.applyFocus()
			return m, nil
		}
		// Fall through to mode-specific handler (Library handles Tab internally).
	}

	// Mode switching shortcuts (only when sidebar has focus).
	if m.focus == FocusSidebar {
		switch strings.ToLower(key) {
		case "q":
			setMode(&m, ModeQuery)
			return m, nil
		case "l":
			setMode(&m, ModeLibrary)
			return m, m.loadLibrary()
		case "w":
			setMode(&m, ModeWorkspace)
			m.syncTabsToLayout()
			return m, nil
		case "h":
			setMode(&m, ModeHistory)
			return m, m.loadHistory()
		}
	}

	// Mode-specific key routing.
	switch m.mode {
	case ModeQuery:
		return m.handleQueryModeKey(msg)
	case ModeLibrary:
		return m.handleLibraryModeKey(msg)
	case ModeWorkspace:
		return m.handleWorkspaceModeKey(msg)
	case ModeHistory:
		return m.handleHistoryModeKey(msg)
	}

	return m, nil
}

func (m Model) handleResultsKey(msg tea.KeyPressMsg, key string) (tea.Model, tea.Cmd) {
	switch key {
	case KeyCtrlC:
		return m, tea.Batch(m.saveAndQuit(), tea.Quit)
	case KeyColon:
		// Activate command line from results view.
		return m, m.layout.CmdLine.Activate()
	case "c":
		// Copy URL to clipboard from results view.
		tab := m.wm.ActiveTab()
		if tab != nil && tab.QueryState.Resource != "" {
			_ = query.CopyToClipboard(tab.QueryState.BuildURL())
			return m, func() tea.Msg {
				return StatusMsg{Text: "URL copied to clipboard", Level: "success"}
			}
		}
	case "p":
		// Copy PowerShell snippet from results view.
		tab := m.wm.ActiveTab()
		if tab != nil && tab.QueryState.Resource != "" {
			if err := query.ExportPowerShell(tab.QueryState); err == nil {
				return m, func() tea.Msg {
					return StatusMsg{Text: "PowerShell snippet copied to clipboard", Level: "success"}
				}
			}
		}
	}
	var cmd tea.Cmd
	m.layout.Results, cmd = m.layout.Results.Update(msg)
	return m, cmd
}

func (m Model) handleQueryModeKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch key {
	case KeyRunQuery:
		return m.runCurrentQuery()
	}

	// Copy shortcuts: work when sidebar or output pane is focused
	// (not builder, to avoid conflicts with filter value editing).
	if m.focus != FocusBuilder {
		switch key {
		case "c":
			tab := m.wm.ActiveTab()
			if tab != nil && tab.QueryState.Resource != "" {
				_ = query.CopyToClipboard(tab.QueryState.BuildURL())
				return m, func() tea.Msg {
					return StatusMsg{Text: "URL copied to clipboard", Level: "success"}
				}
			}
		case "p":
			tab := m.wm.ActiveTab()
			if tab != nil && tab.QueryState.Resource != "" {
				if err := query.ExportPowerShell(tab.QueryState); err == nil {
					return m, func() tea.Msg {
						return StatusMsg{Text: "PowerShell snippet copied to clipboard", Level: "success"}
					}
				}
			}
		}
	}

	// Route to focused pane sub-model.
	switch m.focus {
	case FocusSidebar:
		// When sidebar is focused in Query mode, route to navigator.
		var cmd tea.Cmd
		m.layout.Navigator, cmd = m.layout.Navigator.Update(msg)
		return m, cmd
	case FocusBuilder:
		var cmd tea.Cmd
		m.layout.Builder, cmd = m.layout.Builder.Update(msg)
		return m, cmd
	case FocusOutput:
		var cmd tea.Cmd
		m.layout.Output, cmd = m.layout.Output.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m Model) handleLibraryModeKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.layout.Library, cmd = m.layout.Library.Update(msg)
	return m, cmd
}

func (m Model) handleWorkspaceModeKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.layout.Workspace, cmd = m.layout.Workspace.Update(msg)
	return m, cmd
}

func (m Model) handleHistoryModeKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.layout.History, cmd = m.layout.History.Update(msg)
	return m, cmd
}

// ---------------------------------------------------------------------------
// Tab / workspace helpers
// ---------------------------------------------------------------------------

func (m *Model) syncTabsToLayout() {
	tabs := make([]ui.WorkspaceTab, len(m.wm.Tabs))
	for i, t := range m.wm.Tabs {
		tabs[i] = ui.WorkspaceTab{
			ID:   t.ID,
			Name: t.Name,
		}
	}
	m.layout.Tabs = tabs
	m.layout.ActiveTab = m.wm.ActiveIdx
	m.layout.Workspace.SetTabs(tabs)
}

func (m *Model) loadActiveTabIntoUI() {
	tab := m.wm.ActiveTab()
	if tab == nil {
		return
	}

	resource := m.schema.FindResource(tab.QueryState.Resource)
	if resource != nil {
		m.layout.Builder.SetResource(resource)
		m.layout.Builder.SetState(tab.QueryState)
		m.layout.Output.SetResource(resource)
		m.layout.Output.SetState(tab.QueryState)
		m.layout.StatusBar.SetResource(resource.DisplayName)
		m.layout.StatusBar.SetPropCount(len(tab.QueryState.SelectedProps))
		m.layout.StatusBar.SetFilterCount(len(tab.QueryState.Filters))
	} else {
		m.layout.Builder.SetResource(nil)
		m.layout.Output.SetResource(nil)
		m.layout.Output.SetState(query.DefaultState())
		m.layout.StatusBar.SetResource("")
		m.layout.StatusBar.SetPropCount(0)
		m.layout.StatusBar.SetFilterCount(0)
	}
}

func (m *Model) switchToTabN(n int) {
	if n >= 0 && n < len(m.wm.Tabs) {
		m.wm.ActiveIdx = n
		m.syncTabsToLayout()
		m.loadActiveTabIntoUI()
	}
}

func (m *Model) cycleFocus() {
	switch m.mode {
	case ModeQuery:
		m.focus = (m.focus + 1) % 3 // Sidebar -> Builder -> Output
	default:
		// Library / Workspace: 2-pane (Sidebar <-> Builder as content pane)
		if m.focus == FocusSidebar {
			m.focus = FocusBuilder
		} else {
			m.focus = FocusSidebar
		}
	}
	m.applyFocus()
}

func (m *Model) cycleFocusReverse() {
	switch m.mode {
	case ModeQuery:
		m.focus = (m.focus + 2) % 3
	default:
		if m.focus == FocusSidebar {
			m.focus = FocusBuilder
		} else {
			m.focus = FocusSidebar
		}
	}
	m.applyFocus()
}

// setMode sets the current mode and updates sidebar/status bar accordingly.
// Standalone function (not a method) so it can be called from value-receiver methods
// like handleKeyMsg via setMode(&m, ...).
func setMode(m *Model, mode AppMode) {
	m.mode = mode
	m.focus = FocusSidebar
	m.layout.StatusBar.SetMode(mode.String())

	// Update sidebar active mode.
	switch mode {
	case ModeQuery:
		m.layout.Sidebar.SetActiveMode(ui.SidebarQuery)
	case ModeLibrary:
		m.layout.Sidebar.SetActiveMode(ui.SidebarLibrary)
	case ModeWorkspace:
		m.layout.Sidebar.SetActiveMode(ui.SidebarWorkspace)
	case ModeHistory:
		m.layout.Sidebar.SetActiveMode(ui.SidebarHistory)
	}

	m.updateStatusHints()
	m.applyFocus()
}

func (m *Model) updateStatusHints() {
	switch m.mode {
	case ModeQuery:
		m.layout.StatusBar.SetHints("F5 Run  c Copy  p PS  Tab Pane  Esc Back  ? Help")
	case ModeLibrary:
		m.layout.StatusBar.SetHints("Enter Load  r Run  / Search  Esc Back  ? Help")
	case ModeWorkspace:
		m.layout.StatusBar.SetHints("Enter Switch  n New  r Rename  Esc Back  ? Help")
	case ModeHistory:
		m.layout.StatusBar.SetHints("Enter Run  e Load  d Delete  / Search  Esc Back  ? Help")
	}
}

func (m *Model) applyFocus() {
	m.layout.Sidebar.SetFocused(m.focus == FocusSidebar)
	m.layout.Navigator.SetFocused(m.focus == FocusSidebar && m.mode == ModeQuery)
	m.layout.Builder.SetFocused(m.focus == FocusBuilder)
	m.layout.Output.SetFocused(m.focus == FocusOutput)
}

func (m *Model) propagateSize() {
	m.layout.Results.SetSize(m.width, m.height)
	m.layout.Help.SetSize(m.width, m.height)
	m.layout.Export.SetSize(m.width, m.height)
}

// ---------------------------------------------------------------------------
// Device actions
// ---------------------------------------------------------------------------

func (m Model) executeAction(actionID, deviceID, deviceName string) tea.Cmd {
	token := m.auth.Token
	return func() tea.Msg {
		var err error
		switch actionID {
		case "syncDevice":
			err = graph.SyncDevice(token, deviceID)
		case "rebootNow":
			err = graph.RebootDevice(token, deviceID)
		case "retire":
			err = graph.RetireDevice(token, deviceID)
		case "wipe":
			err = graph.WipeDevice(token, deviceID)
		case "remoteLock":
			err = graph.RemoteLockDevice(token, deviceID)
		case "resetPasscode":
			err = graph.ResetPasscodeDevice(token, deviceID)
		case "locateDevice":
			err = graph.LocateDevice(token, deviceID)
		case "shutDown":
			err = graph.ShutDownDevice(token, deviceID)
		case "disableLostMode":
			err = graph.DisableLostModeDevice(token, deviceID)
		case "bypassActivationLock":
			err = graph.BypassActivationLock(token, deviceID)
		case "collectDiagnostics":
			err = graph.CollectDiagnostics(token, deviceID)
		default:
			err = fmt.Errorf("unknown action: %s", actionID)
		}
		return ui.ActionCompleteMsg{ActionID: actionID, DeviceName: deviceName, Error: err}
	}
}

func (m *Model) executeBulkAction(actionID string, rows []map[string]interface{}) tea.Cmd {
	token := m.auth.Token
	m.layout.BulkProgress.Start(actionID, len(rows))

	return func() tea.Msg {
		var succeeded, failed int
		var errors []ui.BulkActionError

		for _, row := range rows {
			deviceID := ""
			deviceName := ""
			if id, ok := row["id"]; ok {
				deviceID = fmt.Sprintf("%v", id)
			}
			if name, ok := row["deviceName"]; ok {
				deviceName = fmt.Sprintf("%v", name)
			}
			if deviceID == "" {
				failed++
				errors = append(errors, ui.BulkActionError{
					DeviceName: deviceName,
					Error:      "no device ID",
				})
				continue
			}

			var err error
			switch actionID {
			case "syncDevice":
				err = graph.SyncDevice(token, deviceID)
			case "rebootNow":
				err = graph.RebootDevice(token, deviceID)
			case "retire":
				err = graph.RetireDevice(token, deviceID)
			case "wipe":
				err = graph.WipeDevice(token, deviceID)
			case "remoteLock":
				err = graph.RemoteLockDevice(token, deviceID)
			case "resetPasscode":
				err = graph.ResetPasscodeDevice(token, deviceID)
			case "locateDevice":
				err = graph.LocateDevice(token, deviceID)
			case "shutDown":
				err = graph.ShutDownDevice(token, deviceID)
			case "disableLostMode":
				err = graph.DisableLostModeDevice(token, deviceID)
			case "bypassActivationLock":
				err = graph.BypassActivationLock(token, deviceID)
			case "collectDiagnostics":
				err = graph.CollectDiagnostics(token, deviceID)
			default:
				err = fmt.Errorf("unknown action: %s", actionID)
			}

			if err != nil {
				failed++
				errors = append(errors, ui.BulkActionError{
					DeviceName: deviceName,
					Error:      err.Error(),
				})
			} else {
				succeeded++
			}

			time.Sleep(100 * time.Millisecond)
		}

		return ui.BulkActionCompleteMsg{
			Succeeded: succeeded,
			Failed:    failed,
			Errors:    errors,
		}
	}
}

// ---------------------------------------------------------------------------
// History
// ---------------------------------------------------------------------------

func (m Model) loadHistory() tea.Cmd {
	return func() tea.Msg {
		h, err := history.Load()
		if err != nil {
			return historyLoadedMsg{err: err}
		}
		return historyLoadedMsg{entries: h.Entries}
	}
}

// ---------------------------------------------------------------------------
// AI query generation
// ---------------------------------------------------------------------------

func (m Model) toggleAIBar() (Model, tea.Cmd) {
	if m.layout.AIBar.IsActive() {
		cmd := m.layout.AIBar.SetActive(false)
		return m, cmd
	}
	if m.aiClient == nil || !m.aiAvailable {
		cmd := m.layout.AIBar.SetActive(true)
		m.layout.AIBar.SetError("Ollama not detected at " + ollamaEndpoint(m.aiClient))
		return m, cmd
	}
	cmd := m.layout.AIBar.SetActive(true)
	return m, cmd
}

func (m Model) generateAIQuery(input string) tea.Cmd {
	client := m.aiClient
	s := m.schema
	return func() tea.Msg {
		systemPrompt := ai.BuildSystemPrompt(s)
		userPrompt := ai.BuildUserPrompt(input)

		response, err := client.GenerateQuery(systemPrompt, userPrompt)
		if err != nil {
			return AIQueryMsg{Error: fmt.Errorf("AI generation failed: %w", err)}
		}

		state, err := ai.ParseQueryState(response, s)
		if err != nil {
			// Retry once with error context.
			retryPrompt := ai.BuildRetryPrompt(input, err.Error())
			response2, err2 := client.GenerateQuery(systemPrompt, retryPrompt)
			if err2 != nil {
				return AIQueryMsg{Error: fmt.Errorf("AI retry failed: %w", err2)}
			}
			state2, err2 := ai.ParseQueryState(response2, s)
			if err2 != nil {
				return AIQueryMsg{Error: fmt.Errorf("could not generate a valid query: %w", err2)}
			}
			return AIQueryMsg{State: state2}
		}

		return AIQueryMsg{State: state}
	}
}

func ollamaEndpoint(client *ai.Client) string {
	if client != nil {
		return client.Endpoint
	}
	return "localhost:11434"
}

// ---------------------------------------------------------------------------
// Query execution
// ---------------------------------------------------------------------------

func (m Model) runCurrentQuery() (Model, tea.Cmd) {
	tab := m.wm.ActiveTab()
	if tab == nil {
		return m, nil
	}
	qs := tab.QueryState
	if qs.Resource == "" {
		return m, nil
	}

	resource := m.schema.FindResource(qs.Resource)
	if resource == nil {
		return m, nil
	}

	// Check auth state.
	if m.auth == nil || !m.auth.IsConnected {
		m.layout.StatusBar.SetAuthState(ui.AuthConnecting)
		m.authInProgress = true
		return m, m.authenticate(m.mergeScopes(resource.Permissions))
	}

	// Refresh token if needed.
	if m.auth != nil {
		if err := graph.RefreshIfNeeded(m.auth); err != nil {
			m.authInProgress = true
			return m, m.authenticate(m.mergeScopes(resource.Permissions))
		}
	}

	m.layout.StatusBar.SetMessage("Querying...", "info")
	return m, m.executeQuery(qs, resource)
}

// mergeScopes combines resource-specific scopes with configured auth scopes,
// deduplicating the result. This ensures the token has all permissions needed
// for both queries and actions.
func (m Model) mergeScopes(resourceScopes []string) []string {
	seen := make(map[string]bool)
	var merged []string
	for _, s := range m.authScopes {
		if !seen[s] {
			seen[s] = true
			merged = append(merged, s)
		}
	}
	for _, s := range resourceScopes {
		if !seen[s] {
			seen[s] = true
			merged = append(merged, s)
		}
	}
	if len(merged) == 0 {
		return resourceScopes
	}
	return merged
}

func (m Model) authenticate(scopes []string) tea.Cmd {
	// Use tea.ExecProcess to suspend the TUI and give the PowerShell
	// subprocess full terminal access for interactive browser sign-in.
	cmd := graph.AuthCommand(scopes)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		if err != nil {
			return AuthCompleteMsg{Error: fmt.Errorf("authentication failed: %w", err)}
		}
		// Auth succeeded -- read the token written by the PowerShell script.
		state := graph.LoadAuthState()
		if state == nil || !state.IsConnected {
			return AuthCompleteMsg{Error: fmt.Errorf("authentication completed but token not found")}
		}
		return AuthCompleteMsg{State: state}
	})
}

func (m Model) executeQuery(qs query.State, resource *schema.Resource) tea.Cmd {
	token := m.auth.Token
	// Singletons (GET-only, no List) don't support $select/$top/$skip --
	// strip query params and hit the endpoint directly.
	isSingleton := resource.IsSingleton
	return func() tea.Msg {
		var data []byte
		var err error

		if resource.IsPostReport {
			url := qs.BuildURL()
			body := []byte(qs.BuildPostBody())
			data, err = graph.ExecutePostQuery(token, url, body)
		} else {
			var url string
			if isSingleton {
				url = qs.BuildBaseURL()
			} else {
				url = qs.BuildURL()
			}
			data, err = graph.ExecuteQuery(token, url)

			// If the query failed with 400 and we used $select, retry without it.
			// Many Intune Graph endpoints reject certain properties in $select
			// even though they appear in the response.
			if err != nil && !isSingleton && strings.Contains(err.Error(), "400") && len(qs.SelectedProps) > 0 {
				fallbackURL := qs.BuildBaseURL()
				if qs.Top > 0 {
					fallbackURL += fmt.Sprintf("?$top=%d", qs.Top)
				}
				data, err = graph.ExecuteQuery(token, fallbackURL)
			}
		}

		if err != nil {
			return QueryRunMsg{Error: err, RunAt: time.Now()}
		}

		results, parseErr := parseGraphResponse(data)
		if parseErr != nil {
			return QueryRunMsg{Error: parseErr, RunAt: time.Now()}
		}

		return QueryRunMsg{Results: results, RunAt: time.Now()}
	}
}

// parseGraphResponse extracts the value array from a Graph API response.
func parseGraphResponse(data []byte) ([]map[string]interface{}, error) {
	// Try OData value array format first.
	type odataResponse struct {
		Value []map[string]interface{} `json:"value"`
	}
	var odata odataResponse
	if err := json.Unmarshal(data, &odata); err == nil && odata.Value != nil {
		return odata.Value, nil
	}

	// Try single object.
	var single map[string]interface{}
	if err := json.Unmarshal(data, &single); err == nil {
		return []map[string]interface{}{single}, nil
	}

	return nil, fmt.Errorf("unexpected response format")
}

// ---------------------------------------------------------------------------
// Workspace persistence
// ---------------------------------------------------------------------------

// tabBarHitAtX returns which tab index the x-coordinate falls on in the tab bar
// and whether the click hit the trailing new-tab button.
func (m Model) tabBarHitAtX(x int) (int, bool) {
	pos := 0
	for i, tab := range m.wm.Tabs {
		name := tab.Name
		if len(name) > 16 {
			name = name[:16]
		}
		// Tab label: " N name " (padded by lipgloss Padding(0,1))
		labelWidth := len(fmt.Sprintf("%d %s", i+1, name)) + 2 // +2 for padding
		if x >= pos && x < pos+labelWidth {
			return i, false
		}
		pos += labelWidth + 1 // +1 for space between tabs
	}

	newTabWidth := len("+") + 2 // padded by lipgloss Padding(0,1)
	if x >= pos && x < pos+newTabWidth {
		return -1, true
	}

	return -1, false
}

func (m Model) saveAndQuit() tea.Cmd {
	wm := m.wm
	return func() tea.Msg {
		_ = workspace.SaveWorkspace(wm)
		return saveWorkspaceMsg{}
	}
}

// ---------------------------------------------------------------------------
// View
// ---------------------------------------------------------------------------

func (m Model) View() tea.View {
	if m.width == 0 || m.height == 0 {
		v := tea.NewView("Initializing...")
		v.AltScreen = true
		v.MouseMode = tea.MouseModeCellMotion
		return v
	}

	var base string

	m.layout.StatusBar.SetMode(m.mode.String())
	m.layout.ShowResults = m.showResults
	base = ui.RenderWithSidebar(&m.layout, int(m.mode), m.width, m.height)

	// Auth modal overlay.
	if m.authInProgress {
		base = ui.RenderAuthOverlay(base, m.width, m.height)
	}

	// Tab menu overlay.
	if m.layout.TabMenu.IsActive() {
		m.layout.TabMenu.SetSize(m.width, m.height)
		modal := m.layout.TabMenu.View()
		base = ui.OverlayCenter(base, modal, m.width, m.height)
	}

	// Help overlay on top.
	if m.layout.Help.IsActive() {
		base = ui.RenderHelpOverlay(base, &m.layout, m.width, m.height)
	}

	// Results-related modals (row detail, export) overlay on full screen.
	if m.showResults {
		base = ui.RenderResultsModals(base, &m.layout, m.width, m.height)
	}

	// Set mouse pointer cursor (resize indicator on divider hover).
	v := tea.NewView(m.layout.CursorEscapeSeq() + base)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

// loadLibrary returns a Cmd that loads all queries from disk and sends a libraryLoadedMsg.
func (m Model) loadLibrary() tea.Cmd {
	return func() tea.Msg {
		lib, err := library.LoadAll()
		if err != nil {
			return libraryLoadedMsg{err: err}
		}
		return libraryLoadedMsg{queries: lib.Queries}
	}
}

// convertLibraryQueries converts library.SavedQuery slices to ui.SavedQuery slices.
func convertLibraryQueries(queries []library.SavedQuery) []ui.SavedQuery {
	out := make([]ui.SavedQuery, len(queries))
	for i, q := range queries {
		out[i] = ui.SavedQuery{
			ID:            q.ID,
			Name:          q.Name,
			Description:   q.Description,
			Category:      q.Category,
			Tags:          q.Tags,
			State:         q.State,
			Source:        ui.QuerySource(q.Source),
			Contributor:   q.Contributor,
			ContributedAt: q.ContributedAt,
			CreatedAt:     q.CreatedAt,
		}
	}
	return out
}

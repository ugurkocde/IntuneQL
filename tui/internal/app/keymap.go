package app

// Key constants for all keybindings used across the application.
// These match the strings returned by tea.KeyPressMsg.String() in bubbletea v2.
var (
	// Mode switching
	KeyF1 = "f1"
	KeyF2 = "f2"
	KeyF3 = "f3"
	KeyF4 = "f4"
	KeyF5 = "f5"

	// Global actions
	KeyRunQuery  = "r"
	KeyHelp      = "?"
	KeyCtrlC     = "ctrl+c"
	KeyCtrlK     = "ctrl+k" // AI bar toggle
	KeyCtrlP     = "ctrl+p" // tab action menu
	KeyCtrlT     = "ctrl+t" // new tab
	KeyCtrlW     = "ctrl+w" // close tab
	KeyTab       = "tab"    // cycle pane focus
	KeyShiftTab  = "shift+tab"
	KeyEsc       = "esc"
	KeyEnter     = "enter"
	KeyBackspace = "backspace"

	// Tab navigation
	KeyCtrlTab         = "ctrl+tab"
	KeyCtrlShiftTab    = "ctrl+shift+tab"
	KeyAltBracketRight = "alt+]"
	KeyAltBracketLeft  = "alt+["
	KeyCtrl1           = "ctrl+1"
	KeyCtrl2           = "ctrl+2"
	KeyCtrl3           = "ctrl+3"
	KeyCtrl4           = "ctrl+4"
	KeyCtrl5           = "ctrl+5"
	KeyCtrl6           = "ctrl+6"
	KeyCtrl7           = "ctrl+7"
	KeyCtrl8           = "ctrl+8"

	// Command line
	KeyColon = ":"

	// Navigation
	KeyUp    = "up"
	KeyDown  = "down"
	KeyLeft  = "left"
	KeyRight = "right"
	KeySpace = "space"
	KeySlash = "/"

	// Builder/Library actions
	KeySaveQuery   = "s"
	KeyDeleteQuery = "d"
	KeySelectAll   = "a"
	KeyClearAll    = "n"
	KeyExport      = "e"
	KeyAction      = "a"

	// Export modal
	KeyExportPowerShell = "p"
	KeyExportCurl       = "c"
	KeyExportURL        = "u"
	KeyExportJSON       = "n"
)

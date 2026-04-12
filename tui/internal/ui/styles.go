package ui

import "charm.land/lipgloss/v2"

// Color palette -- dark theme with explicit backgrounds.
// The app paints its own background on all rendered areas so it looks
// consistent regardless of the terminal's color scheme.
//
// IMPORTANT: Every style that renders text MUST include an explicit
// Background() call. Without it, styled text generates ANSI resets
// that let the terminal's native background bleed through.
var (
	// Brand / semantic colors.
	ColorPurple       = lipgloss.Color("#6366F1") // indigo-500: richer, more saturated
	ColorPurpleBright = lipgloss.Color("#818CF8") // indigo-400: better contrast on dark
	ColorPurpleDim    = lipgloss.Color("#4338CA") // indigo-700: deeper accent
	ColorPurpleBg     = lipgloss.Color("#1E1B4B") // indigo-950: darker, richer bg
	ColorGreen        = lipgloss.Color("#34D399") // emerald-400: warmer, more vivid
	ColorBlue         = lipgloss.Color("#60A5FA") // blue-400: brighter, better readability
	ColorSelectBg     = lipgloss.Color("#1E3A5F") // deeper navy: less harsh selection
	ColorYellow       = lipgloss.Color("#FDE68A") // amber-200: warmer, easier to read
	ColorCyan         = lipgloss.Color("#67E8F9") // cyan-300: brighter, more pop
	ColorOrange       = lipgloss.Color("#FB923C") // orange-400: more vibrant
	ColorRed          = lipgloss.Color("#F87171") // red-400: softer, less harsh
	ColorAmber        = lipgloss.Color("#FBBF24") // amber-400: warmer gold

	// Theme colors.
	ColorBg        = lipgloss.Color("#0A0A0F") // slightly blue-tinted black
	ColorSidebarBg = lipgloss.Color("#111118") // subtle blue undertone
	ColorSurface   = lipgloss.Color("#1A1A24") // elevated surface with blue tint
	ColorBorder    = lipgloss.Color("#2A2A3A") // blue-tinted border
	ColorStripe    = lipgloss.Color("#0E0E14") // subtle zebra stripe
	ColorPrimary   = lipgloss.Color("#E2E8F0") // slate-200: warmer than pure gray
	ColorSecondary = lipgloss.Color("#94A3B8") // slate-400: better mid-tone
	ColorDim       = lipgloss.Color("#64748B") // slate-500: readable dim text
	ColorBright    = lipgloss.Color("#F8FAFC") // slate-50: warm white

	// --- Component styles ---

	// Pane styles control background and padding. The app paints its own
	// background on all rendered areas so it looks consistent regardless of
	// the terminal's color scheme.

	// StyleFocusBorder shows a purple left accent bar when a pane is focused.
	// Uses PaddingLeft(0) + BorderLeft(true) with a single-char border = 1 col,
	// matching StyleInactiveBorder's PaddingLeft(1) = 1 col. Total width is identical.
	StyleFocusBorder = lipgloss.NewStyle().
				Background(ColorBg).
				PaddingLeft(0).
				PaddingRight(1).
				Border(lipgloss.Border{Left: "\u2503"}, false, false, false, true).
				BorderBackground(ColorBg).
				BorderForeground(ColorPurple)

	StyleInactiveBorder = lipgloss.NewStyle().
				Background(ColorBg).
				PaddingLeft(1).
				PaddingRight(1)

	StyleSelected = lipgloss.NewStyle().
			Background(ColorSelectBg).
			Foreground(ColorBright)

	StyleSectionTitle = lipgloss.NewStyle().
				Foreground(ColorPurple).
				Background(ColorBg).
				Bold(true)

	StyleSectionLabel = lipgloss.NewStyle().
				Foreground(ColorYellow).
				Background(ColorBg).
				Bold(true)

	StyleStatusBar = lipgloss.NewStyle().
			Background(ColorPurpleDim).
			Foreground(ColorBright).
			Padding(0, 1)

	StyleTabActive = lipgloss.NewStyle().
			Background(ColorPurple).
			Foreground(ColorBright).
			Bold(true).
			Padding(0, 1)

	StyleTabInactive = lipgloss.NewStyle().
				Background(ColorSurface).
				Foreground(ColorDim).
				Padding(0, 1)

	StyleURL = lipgloss.NewStyle().
			Foreground(ColorCyan).
			Background(ColorBg).
			Faint(true)

	StyleModal = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorPurpleDim).
			Background(ColorSurface).
			Padding(1, 2)

	// AI bar styles.
	StyleAIBar = lipgloss.NewStyle().
			Background(ColorSurface).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(ColorPurple).
			BorderTop(true).
			BorderBottom(true).
			Padding(0, 1)

	StyleAIPrompt = lipgloss.NewStyle().
			Foreground(ColorPurple).
			Background(ColorBg).
			Bold(true)

	StyleAILoading = lipgloss.NewStyle().
			Foreground(ColorAmber).
			Background(ColorBg).
			Italic(true)

	StyleAIError = lipgloss.NewStyle().
			Foreground(ColorRed).
			Background(ColorBg)

	StyleAISuccess = lipgloss.NewStyle().
			Foreground(ColorGreen).
			Background(ColorBg)

	// Query source badges for library view.
	StyleCommunityBadge = lipgloss.NewStyle().
				Foreground(ColorCyan).
				Background(ColorBg).
				Bold(true)

	StylePersonalBadge = lipgloss.NewStyle().
				Foreground(ColorAmber).
				Background(ColorBg).
				Bold(true)

	StyleContributor = lipgloss.NewStyle().
				Foreground(ColorDim).
				Background(ColorBg).
				Italic(true)

	// Sidebar styles.
	StyleSidebarHeader = lipgloss.NewStyle().
				Foreground(ColorPurple).
				Background(ColorSidebarBg).
				Bold(true)

	StyleSidebarSeparator = lipgloss.NewStyle().
				Foreground(ColorBorder).
				Background(ColorSidebarBg)

	StyleSidebarMenuItem = lipgloss.NewStyle().
				Foreground(ColorSecondary).
				Background(ColorSidebarBg)

	StyleSidebarMenuActive = lipgloss.NewStyle().
				Foreground(ColorBright).
				Background(ColorSidebarBg).
				Bold(true)

	StyleSidebarMenuDimmed = lipgloss.NewStyle().
				Foreground(ColorDim).
				Background(ColorSidebarBg)

	StyleSidebarKey = lipgloss.NewStyle().
			Foreground(ColorPurple).
			Background(ColorSidebarBg).
			Bold(true)

	StyleSidebarAuth = lipgloss.NewStyle().
				Foreground(ColorDim).
				Background(ColorSidebarBg)
)

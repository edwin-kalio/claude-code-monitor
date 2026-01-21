// Package styles provides Lipgloss style definitions for the TUI
package styles

import "github.com/charmbracelet/lipgloss"

// ==================== Layout ====================

var (
	// Border styles
	NormalBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(BorderColor)

	FocusedBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(BorderFocusedColor)

	// Separator
	Separator = lipgloss.NewStyle().
			Foreground(Comment)
)

// ==================== Header ====================

var (
	Header = lipgloss.NewStyle().
		Background(CurrentLine).
		Padding(0, 1)

	HeaderTitle = lipgloss.NewStyle().
			Foreground(Cyan).
			Bold(true)

	HeaderClock = lipgloss.NewStyle().
			Foreground(Comment)

	HeaderFlash = lipgloss.NewStyle().
			Foreground(Yellow).
			Bold(true)
)

// ==================== Session List ====================

var (
	SessionListTitle = lipgloss.NewStyle().
				Foreground(TitleColor).
				Bold(true).
				MarginLeft(1)

	SessionItemNormal = lipgloss.NewStyle().
				Foreground(Foreground).
				Padding(0, 1)

	SessionItemSelected = lipgloss.NewStyle().
				Foreground(Foreground).
				Background(Selection).
				Bold(true).
				Padding(0, 1)

	SessionItemActive = lipgloss.NewStyle().
				Foreground(StatusActive).
				Padding(0, 1)

	SessionItemStale = lipgloss.NewStyle().
				Foreground(StatusStale).
				Padding(0, 1)
)

// ==================== Log Stream ====================

var (
	LogStreamTitle = lipgloss.NewStyle().
			Foreground(TitleColor).
			Bold(true).
			MarginLeft(1)

	Timestamp = lipgloss.NewStyle().
			Foreground(Comment)

	ScrollIndicator = lipgloss.NewStyle().
			Foreground(Yellow).
			Bold(true)

	// Details box
	DetailsBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Comment).
			Padding(0, 1).
			MarginLeft(2)

	// Diff styles
	DiffAdded = lipgloss.NewStyle().
			Foreground(Green)

	DiffRemoved = lipgloss.NewStyle().
			Foreground(Red)
)

// ==================== Tool Tags ====================

var (
	ToolTagFile = lipgloss.NewStyle().
			Foreground(Background).
			Background(ToolFileColor).
			Padding(0, 1).
			Bold(true)

	ToolTagSearch = lipgloss.NewStyle().
			Foreground(Background).
			Background(ToolSearchColor).
			Padding(0, 1).
			Bold(true)

	ToolTagCommand = lipgloss.NewStyle().
			Foreground(Background).
			Background(ToolCommandColor).
			Padding(0, 1).
			Bold(true)

	ToolTagWeb = lipgloss.NewStyle().
			Foreground(Background).
			Background(ToolWebColor).
			Padding(0, 1).
			Bold(true)

	ToolTagAgent = lipgloss.NewStyle().
			Foreground(Background).
			Background(ToolAgentColor).
			Padding(0, 1).
			Bold(true)

	ToolTagError = lipgloss.NewStyle().
			Foreground(Background).
			Background(ToolErrorColor).
			Padding(0, 1).
			Bold(true)

	ToolTagMessage = lipgloss.NewStyle().
			Foreground(Comment).
			Padding(0, 1)

	ToolTagThinking = lipgloss.NewStyle().
			Foreground(Purple).
			Italic(true).
			Padding(0, 1)

	ToolTagUser = lipgloss.NewStyle().
			Foreground(Pink).
			Bold(true).
			Padding(0, 1)

	ToolTagDefault = lipgloss.NewStyle().
			Foreground(Foreground).
			Padding(0, 1)
)

// ==================== Activity Bar ====================

var (
	ActivityBar = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(BorderColor).
			Padding(0, 1)

	ActivityBarTitle = lipgloss.NewStyle().
				Foreground(TitleColor).
				Bold(true)
)

// ==================== Search Bar ====================

var (
	SearchBar = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Cyan).
			Padding(0, 1)

	Cursor = lipgloss.NewStyle().
		Foreground(Cyan).
		Bold(true)
)

// ==================== Help Overlay ====================

var (
	HelpBox = lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(Cyan).
		Padding(1, 2).
		Background(Background)
)

// ==================== Status Line ====================

var (
	StatusLine = lipgloss.NewStyle().
			Foreground(Comment).
			Padding(0, 1)
)

// ==================== Empty State ====================

var (
	EmptyState = lipgloss.NewStyle().
			Foreground(Comment).
			Align(lipgloss.Center).
			Padding(2)
)

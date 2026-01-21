package styles

import "github.com/charmbracelet/lipgloss"

// Dracula-inspired color palette
var (
	// Base colors
	Background  = lipgloss.Color("#282a36")
	Foreground  = lipgloss.Color("#f8f8f2")
	CurrentLine = lipgloss.Color("#44475a")
	Comment     = lipgloss.Color("#6272a4")
	Selection   = lipgloss.Color("#44475a")

	// Accent colors
	Cyan   = lipgloss.Color("#8be9fd")
	Green  = lipgloss.Color("#50fa7b")
	Orange = lipgloss.Color("#ffb86c")
	Pink   = lipgloss.Color("#ff79c6")
	Purple = lipgloss.Color("#bd93f9")
	Red    = lipgloss.Color("#ff5555")
	Yellow = lipgloss.Color("#f1fa8c")

	// Tool colors (matching original spec)
	ToolFileColor    = Green  // Edit, Write, Read
	ToolSearchColor  = Cyan   // Glob, Grep
	ToolCommandColor = Yellow // Bash
	ToolWebColor     = Orange // WebFetch, WebSearch
	ToolAgentColor   = Purple // Task
	ToolErrorColor   = Red    // Errors

	// Status colors
	StatusActive = Green
	StatusIdle   = Foreground
	StatusStale  = Comment

	// UI colors
	BorderColor        = Comment
	BorderFocusedColor = Cyan
	TitleColor         = Cyan
	SubtitleColor      = Comment
)

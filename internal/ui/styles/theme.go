package styles

import "github.com/charmbracelet/lipgloss"

// Theme defines a color theme
type Theme struct {
	Name string

	Background  lipgloss.Color
	Foreground  lipgloss.Color
	CurrentLine lipgloss.Color
	Comment     lipgloss.Color
	Selection   lipgloss.Color

	Cyan   lipgloss.Color
	Green  lipgloss.Color
	Orange lipgloss.Color
	Pink   lipgloss.Color
	Purple lipgloss.Color
	Red    lipgloss.Color
	Yellow lipgloss.Color
}

// DarkTheme is the default dark theme (Dracula-inspired)
var DarkTheme = Theme{
	Name:        "dark",
	Background:  lipgloss.Color("#282a36"),
	Foreground:  lipgloss.Color("#f8f8f2"),
	CurrentLine: lipgloss.Color("#44475a"),
	Comment:     lipgloss.Color("#6272a4"),
	Selection:   lipgloss.Color("#44475a"),
	Cyan:        lipgloss.Color("#8be9fd"),
	Green:       lipgloss.Color("#50fa7b"),
	Orange:      lipgloss.Color("#ffb86c"),
	Pink:        lipgloss.Color("#ff79c6"),
	Purple:      lipgloss.Color("#bd93f9"),
	Red:         lipgloss.Color("#ff5555"),
	Yellow:      lipgloss.Color("#f1fa8c"),
}

// LightTheme is a light color scheme
var LightTheme = Theme{
	Name:        "light",
	Background:  lipgloss.Color("#f8f8f8"),
	Foreground:  lipgloss.Color("#282a36"),
	CurrentLine: lipgloss.Color("#e8e8e8"),
	Comment:     lipgloss.Color("#6272a4"),
	Selection:   lipgloss.Color("#d0d0d0"),
	Cyan:        lipgloss.Color("#0891b2"),
	Green:       lipgloss.Color("#16a34a"),
	Orange:      lipgloss.Color("#ea580c"),
	Pink:        lipgloss.Color("#db2777"),
	Purple:      lipgloss.Color("#7c3aed"),
	Red:         lipgloss.Color("#dc2626"),
	Yellow:      lipgloss.Color("#ca8a04"),
}

var currentTheme = DarkTheme

// SetTheme changes the active theme
func SetTheme(theme Theme) {
	currentTheme = theme

	// Update color variables
	Background = theme.Background
	Foreground = theme.Foreground
	CurrentLine = theme.CurrentLine
	Comment = theme.Comment
	Selection = theme.Selection
	Cyan = theme.Cyan
	Green = theme.Green
	Orange = theme.Orange
	Pink = theme.Pink
	Purple = theme.Purple
	Red = theme.Red
	Yellow = theme.Yellow

	// Update derived colors
	ToolFileColor = theme.Green
	ToolSearchColor = theme.Cyan
	ToolCommandColor = theme.Yellow
	ToolWebColor = theme.Orange
	ToolAgentColor = theme.Purple
	ToolErrorColor = theme.Red
	StatusActive = theme.Green
	StatusIdle = theme.Foreground
	StatusStale = theme.Comment
	BorderColor = theme.Comment
	BorderFocusedColor = theme.Cyan
	TitleColor = theme.Cyan
	SubtitleColor = theme.Comment

	// Reinitialize styles
	initStyles()
}

// GetTheme returns the current theme
func GetTheme() Theme {
	return currentTheme
}

// initStyles reinitializes all styles (called when theme changes)
func initStyles() {
	// Layout
	NormalBorder = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(BorderColor)

	FocusedBorder = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(BorderFocusedColor)

	Separator = lipgloss.NewStyle().
		Foreground(Comment)

	// Header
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

	// Session List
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

	// Log Stream
	LogStreamTitle = lipgloss.NewStyle().
		Foreground(TitleColor).
		Bold(true).
		MarginLeft(1)

	Timestamp = lipgloss.NewStyle().
		Foreground(Comment)

	ScrollIndicator = lipgloss.NewStyle().
		Foreground(Yellow).
		Bold(true)

	DetailsBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Comment).
		Padding(0, 1).
		MarginLeft(2)

	DiffAdded = lipgloss.NewStyle().
		Foreground(Green)

	DiffRemoved = lipgloss.NewStyle().
		Foreground(Red)

	// Tool Tags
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

	// Activity Bar
	ActivityBar = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(BorderColor).
		Padding(0, 1)

	ActivityBarTitle = lipgloss.NewStyle().
		Foreground(TitleColor).
		Bold(true)

	// Search Bar
	SearchBar = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Cyan).
		Padding(0, 1)

	Cursor = lipgloss.NewStyle().
		Foreground(Cyan).
		Bold(true)

	// Help
	HelpBox = lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(Cyan).
		Padding(1, 2).
		Background(Background)

	// Status Line
	StatusLine = lipgloss.NewStyle().
		Foreground(Comment).
		Padding(0, 1)

	// Empty State
	EmptyState = lipgloss.NewStyle().
		Foreground(Comment).
		Align(lipgloss.Center).
		Padding(2)
}

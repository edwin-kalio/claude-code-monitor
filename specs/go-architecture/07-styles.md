# Lipgloss Styles Specification

## Overview

All styles are defined centrally in the styles package using Lipgloss. The design follows a Dracula-inspired dark theme with clear visual hierarchy.

## Package Structure

```
internal/ui/styles/
├── styles.go       # All style definitions
├── theme.go        # Theme management
└── colors.go       # Color palette
```

---

## Color Palette

```go
// internal/ui/styles/colors.go

package styles

import "github.com/charmbracelet/lipgloss"

// Dracula-inspired color palette
var (
    // Base colors
    Background    = lipgloss.Color("#282a36")
    Foreground    = lipgloss.Color("#f8f8f2")
    CurrentLine   = lipgloss.Color("#44475a")
    Comment       = lipgloss.Color("#6272a4")
    Selection     = lipgloss.Color("#44475a")

    // Accent colors
    Cyan          = lipgloss.Color("#8be9fd")
    Green         = lipgloss.Color("#50fa7b")
    Orange        = lipgloss.Color("#ffb86c")
    Pink          = lipgloss.Color("#ff79c6")
    Purple        = lipgloss.Color("#bd93f9")
    Red           = lipgloss.Color("#ff5555")
    Yellow        = lipgloss.Color("#f1fa8c")

    // Tool colors (matching original spec)
    ToolFileColor    = Green   // Edit, Write, Read
    ToolSearchColor  = Cyan    // Glob, Grep
    ToolCommandColor = Yellow  // Bash
    ToolWebColor     = Orange  // WebFetch, WebSearch
    ToolAgentColor   = Purple  // Task
    ToolErrorColor   = Red     // Errors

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
```

---

## Style Definitions

```go
// internal/ui/styles/styles.go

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
```

---

## Theme System

```go
// internal/ui/styles/theme.go

package styles

import "github.com/charmbracelet/lipgloss"

// Theme defines a color theme
type Theme struct {
    Name string

    Background    lipgloss.Color
    Foreground    lipgloss.Color
    CurrentLine   lipgloss.Color
    Comment       lipgloss.Color
    Selection     lipgloss.Color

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

    // Reinitialize styles with new colors
    initStyles()
}

// GetTheme returns the current theme
func GetTheme() Theme {
    return currentTheme
}

// initStyles reinitializes all styles (called when theme changes)
func initStyles() {
    // Update styles that reference colors...
    // This would be implemented to rebuild all style definitions
}
```

---

## Visual Reference

```
┌─────────────────────────────────────────────────────────────────────────────┐
│  Claude Code Monitor                                           14:32:15 UTC │ ← Header (CurrentLine bg)
├───────────────────────────────────┬─────────────────────────────────────────┤
│  ACTIVE SESSIONS                  │  LOG STREAM: kalio/platform             │ ← Cyan titles
│  ─────────────────────────────────│  ────────────────────────────────────── │
│  ▶ kalio/platform     [2m ago]   │                                         │ ← Selected (Selection bg)
│    Branch: feature/auth           │  14:32:12 [Read] src/services/auth.ts   │ ← Cyan tag
│    Tools: Edit(3) Bash(2)         │  > Reading file to understand auth flow │
│    Tokens: 12.4k in / 3.2k out    │                                         │
│                                   │  14:32:15 [Edit] src/services/auth.ts   │ ← Green tag
│  ○ other-project      [5m ago]   │  > Adding JWT validation logic          │
│    Branch: main                   │  - const token = req.headers.auth...    │ ← Red (removed)
│    Tools: Grep(1) Read(2)         │  + const token = validateJWT(req...     │ ← Green (added)
│    Tokens: 8.1k in / 1.8k out     │                                         │
│                                   │  14:32:18 [Bash] bun run test           │ ← Yellow tag
│                                   │  > Running test suite                   │
│                                   │  ✓ 42 tests passed                      │
│                                   │                                         │
├───────────────────────────────────┴─────────────────────────────────────────┤
│  CURRENT ACTIVITY                                                           │
│  ───────────────────────────────────────────────────────────────────────── │
│  🤖 Analyzing test results and preparing to fix failing assertions...       │
│                                                                             │
│  Todo: [■■■░░] 3/5 - Fix type errors in auth service                       │
└─────────────────────────────────────────────────────────────────────────────┘
  [Tab] Switch  [Enter] Expand  [/] Search  [f] Fullscreen  [?] Help  [q] Quit  ← Comment color
```

---

## Tool Color Reference

| Tool | Color | Hex | Use |
|------|-------|-----|-----|
| Edit | Green | `#50fa7b` | File modifications |
| Write | Green | `#50fa7b` | File creation |
| Read | Cyan | `#8be9fd` | File reading |
| Glob | Cyan | `#8be9fd` | Pattern search |
| Grep | Cyan | `#8be9fd` | Content search |
| Bash | Yellow | `#f1fa8c` | Commands |
| Task | Purple | `#bd93f9` | Agent tasks |
| WebFetch | Orange | `#ffb86c` | Web fetching |
| WebSearch | Orange | `#ffb86c` | Web search |
| Error | Red | `#ff5555` | Errors |

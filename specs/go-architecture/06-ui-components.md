# UI Component Specifications

## Component Overview

Each component follows the Bubbletea pattern with Model, Init, Update, and View methods.

```
internal/ui/components/
├── header/
│   ├── header.go       # Header component
│   └── view.go         # Rendering
├── sessionlist/
│   ├── list.go         # Session list
│   ├── item.go         # List item delegate
│   └── view.go         # Rendering
├── logstream/
│   ├── stream.go       # Log stream
│   ├── entry.go        # Entry rendering
│   └── view.go         # Rendering
├── activitybar/
│   ├── bar.go          # Activity bar
│   └── view.go         # Rendering
└── help/
    └── help.go         # Help overlay
```

---

## Header Component

### Model

```go
// internal/ui/components/header/header.go

package header

import (
    "time"

    tea "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/lipgloss"

    "github.com/yourusername/ccm/internal/ui/styles"
)

// Model represents the header component
type Model struct {
    width     int
    title     string
    clock     time.Time
    flashMsg  string      // Temporary flash message
    flashTime time.Time   // When flash was set
}

// New creates a new header model
func New() Model {
    return Model{
        title: "Claude Code Monitor",
        clock: time.Now(),
    }
}

// Init initializes the header
func (m Model) Init() tea.Cmd {
    return nil
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
    switch msg := msg.(type) {
    case TickMsg:
        m.clock = time.Time(msg)
        // Clear flash after 3 seconds
        if !m.flashTime.IsZero() && time.Since(m.flashTime) > 3*time.Second {
            m.flashMsg = ""
            m.flashTime = time.Time{}
        }
    }
    return m, nil
}

// SetWidth sets the component width
func (m Model) SetWidth(w int) Model {
    m.width = w
    return m
}

// Flash shows a temporary message
func (m Model) Flash(msg string) Model {
    m.flashMsg = msg
    m.flashTime = time.Now()
    return m
}

// TickMsg is received from the main app
type TickMsg time.Time
```

### View

```go
// internal/ui/components/header/view.go

package header

import (
    "github.com/charmbracelet/lipgloss"

    "github.com/yourusername/ccm/internal/ui/styles"
)

// View renders the header
func (m Model) View() string {
    title := styles.HeaderTitle.Render(m.title)
    clock := styles.HeaderClock.Render(m.clock.Format("15:04:05 UTC"))

    // Flash message in middle
    middle := ""
    if m.flashMsg != "" {
        middle = styles.HeaderFlash.Render(m.flashMsg)
    }

    // Calculate spacing
    titleWidth := lipgloss.Width(title)
    clockWidth := lipgloss.Width(clock)
    middleWidth := lipgloss.Width(middle)

    gap := m.width - titleWidth - clockWidth - middleWidth
    if gap < 0 {
        gap = 1
    }

    padding := lipgloss.NewStyle().Width(gap).Render("")

    return styles.Header.Width(m.width).Render(
        lipgloss.JoinHorizontal(
            lipgloss.Left,
            title,
            padding,
            middle,
            clock,
        ),
    )
}
```

---

## Session List Component

### Model

```go
// internal/ui/components/sessionlist/list.go

package sessionlist

import (
    "github.com/charmbracelet/bubbles/list"
    tea "github.com/charmbracelet/bubbletea"

    "github.com/yourusername/ccm/internal/domain"
    "github.com/yourusername/ccm/internal/ui/styles"
)

// Model represents the session list component
type Model struct {
    list     list.Model
    sessions []domain.Session
    width    int
    height   int
}

// New creates a new session list
func New() Model {
    l := list.New([]list.Item{}, newItemDelegate(), 0, 0)
    l.Title = "ACTIVE SESSIONS"
    l.SetShowStatusBar(false)
    l.SetFilteringEnabled(false)
    l.SetShowHelp(false)
    l.Styles.Title = styles.SessionListTitle

    return Model{list: l}
}

// Init initializes the component
func (m Model) Init() tea.Cmd {
    return nil
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        switch msg.String() {
        case "up", "k":
            m.list, _ = m.list.Update(msg)
        case "down", "j":
            m.list, _ = m.list.Update(msg)
        case "enter":
            if i, ok := m.list.SelectedItem().(sessionItem); ok {
                return m, func() tea.Msg {
                    return SelectionMsg{SessionID: i.session.ID}
                }
            }
        }
    }
    return m, nil
}

// SetSessions updates the session list
func (m Model) SetSessions(sessions []domain.Session) Model {
    m.sessions = sessions

    items := make([]list.Item, len(sessions))
    for i, s := range sessions {
        items[i] = sessionItem{session: s}
    }
    m.list.SetItems(items)

    return m
}

// SetDimensions sets the component dimensions
func (m Model) SetDimensions(w, h int) Model {
    m.width = w
    m.height = h
    m.list.SetSize(w-2, h-2) // -2 for borders
    return m
}

// SelectedSession returns the currently selected session
func (m Model) SelectedSession() *domain.Session {
    if i, ok := m.list.SelectedItem().(sessionItem); ok {
        return &i.session
    }
    return nil
}

// SelectionMsg is sent when a session is selected
type SelectionMsg struct {
    SessionID string
}
```

### Item Delegate

```go
// internal/ui/components/sessionlist/item.go

package sessionlist

import (
    "fmt"
    "io"
    "strings"

    "github.com/charmbracelet/bubbles/list"
    tea "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/lipgloss"

    "github.com/yourusername/ccm/internal/domain"
    "github.com/yourusername/ccm/internal/ui/styles"
)

// sessionItem wraps a session for the list
type sessionItem struct {
    session domain.Session
}

func (i sessionItem) FilterValue() string {
    return i.session.DisplayName
}

// itemDelegate renders session items
type itemDelegate struct{}

func newItemDelegate() itemDelegate {
    return itemDelegate{}
}

func (d itemDelegate) Height() int                             { return 4 }
func (d itemDelegate) Spacing() int                            { return 1 }
func (d itemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d itemDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
    i, ok := item.(sessionItem)
    if !ok {
        return
    }

    s := i.session
    isSelected := index == m.Index()

    // Build the lines
    var lines []string

    // Line 1: indicator + name + time
    indicator := "○"
    if isSelected {
        indicator = "▶"
    }
    line1 := fmt.Sprintf("%s %s [%s]", indicator, s.DisplayName, s.TimeSinceActivity())
    lines = append(lines, line1)

    // Line 2: branch
    if s.Branch != "" {
        lines = append(lines, fmt.Sprintf("  Branch: %s", s.Branch))
    }

    // Line 3: tools
    tools := s.TopTools(3)
    if len(tools) > 0 {
        toolStrs := make([]string, len(tools))
        for i, t := range tools {
            toolStrs[i] = t.String()
        }
        lines = append(lines, fmt.Sprintf("  Tools: %s", strings.Join(toolStrs, " ")))
    }

    // Line 4: tokens
    lines = append(lines, fmt.Sprintf("  Tokens: %s in / %s out",
        s.TokenUsage.FormattedInput(),
        s.TokenUsage.FormattedOutput(),
    ))

    // Apply styling
    content := strings.Join(lines, "\n")

    var style lipgloss.Style
    switch {
    case isSelected:
        style = styles.SessionItemSelected
    case s.ActivityStatus() == domain.StatusActive:
        style = styles.SessionItemActive
    case s.ActivityStatus() == domain.StatusStale:
        style = styles.SessionItemStale
    default:
        style = styles.SessionItemNormal
    }

    fmt.Fprint(w, style.Render(content))
}
```

### View

```go
// internal/ui/components/sessionlist/view.go

package sessionlist

import (
    "github.com/charmbracelet/lipgloss"

    "github.com/yourusername/ccm/internal/ui/styles"
)

// View renders the session list
func (m Model) View() string {
    if len(m.sessions) == 0 {
        return m.renderEmpty()
    }
    return m.list.View()
}

// ViewCompact renders the compact view
func (m Model) ViewCompact() string {
    var lines []string
    for i, s := range m.sessions {
        indicator := "○"
        if i == m.list.Index() {
            indicator = "▶"
        }
        tool := ""
        if tools := s.TopTools(1); len(tools) > 0 {
            tool = tools[0].String()
        }
        lines = append(lines, fmt.Sprintf("%s %s [%s] %s",
            indicator, s.DisplayName, s.TimeSinceActivity(), tool))
    }
    return strings.Join(lines, "\n")
}

// renderEmpty renders the empty state
func (m Model) renderEmpty() string {
    return styles.EmptyState.Render(
        lipgloss.JoinVertical(
            lipgloss.Center,
            "",
            "No active Claude Code sessions found",
            "",
            "Start a session with: claude",
            "",
        ),
    )
}
```

---

## Log Stream Component

### Model

```go
// internal/ui/components/logstream/stream.go

package logstream

import (
    "github.com/charmbracelet/bubbles/viewport"
    tea "github.com/charmbracelet/bubbletea"

    "github.com/yourusername/ccm/internal/domain"
    "github.com/yourusername/ccm/internal/ui/styles"
)

// Model represents the log stream component
type Model struct {
    viewport   viewport.Model
    activities []domain.Activity
    sessionID  string
    filter     string
    width      int
    height     int
    autoScroll bool
    expanded   map[string]bool // Activity ID -> expanded state
}

// New creates a new log stream
func New() Model {
    vp := viewport.New(0, 0)
    vp.YPosition = 0

    return Model{
        viewport:   vp,
        autoScroll: true,
        expanded:   make(map[string]bool),
    }
}

// Init initializes the component
func (m Model) Init() tea.Cmd {
    return nil
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
    var cmd tea.Cmd

    switch msg := msg.(type) {
    case tea.KeyMsg:
        switch msg.String() {
        case "up", "k":
            m.viewport, cmd = m.viewport.Update(msg)
            m.autoScroll = false
        case "down", "j":
            m.viewport, cmd = m.viewport.Update(msg)
            // Re-enable auto-scroll if at bottom
            if m.viewport.AtBottom() {
                m.autoScroll = true
            }
        case "g":
            m.viewport.GotoTop()
            m.autoScroll = false
        case "G":
            m.viewport.GotoBottom()
            m.autoScroll = true
        case "enter":
            m = m.toggleExpanded()
        case "pageup", "ctrl+u":
            m.viewport.ViewUp()
            m.autoScroll = false
        case "pagedown", "ctrl+d":
            m.viewport.ViewDown()
            if m.viewport.AtBottom() {
                m.autoScroll = true
            }
        }
    }

    return m, cmd
}

// SetSession sets the session and activities to display
func (m Model) SetSession(sessionID string, activities []domain.Activity) Model {
    m.sessionID = sessionID
    m.activities = activities
    m.expanded = make(map[string]bool)
    m.updateContent()
    if m.autoScroll {
        m.viewport.GotoBottom()
    }
    return m
}

// AddActivity adds a new activity
func (m Model) AddActivity(activity domain.Activity) Model {
    m.activities = append(m.activities, activity)
    m.updateContent()
    if m.autoScroll {
        m.viewport.GotoBottom()
    }
    return m
}

// SetFilter sets the activity filter
func (m Model) SetFilter(filter string) Model {
    m.filter = filter
    m.updateContent()
    return m
}

// SetDimensions sets component dimensions
func (m Model) SetDimensions(w, h int) Model {
    m.width = w
    m.height = h
    m.viewport.Width = w - 2
    m.viewport.Height = h - 2
    m.updateContent()
    return m
}

// toggleExpanded toggles the expanded state of the selected entry
func (m Model) toggleExpanded() Model {
    // Find entry at current viewport position
    // This is simplified - real implementation would track cursor
    if len(m.activities) > 0 {
        idx := len(m.activities) - 1 // Simplified: toggle last
        act := m.activities[idx]
        m.expanded[act.ID] = !m.expanded[act.ID]
        m.updateContent()
    }
    return m
}

// updateContent rebuilds the viewport content
func (m *Model) updateContent() {
    content := m.renderActivities()
    m.viewport.SetContent(content)
}

// ScrollMsg indicates scroll position changed
type ScrollMsg struct {
    AtBottom bool
}
```

### Entry Rendering

```go
// internal/ui/components/logstream/entry.go

package logstream

import (
    "fmt"
    "strings"

    "github.com/charmbracelet/lipgloss"

    "github.com/yourusername/ccm/internal/domain"
    "github.com/yourusername/ccm/internal/ui/styles"
)

// renderActivities renders all activities
func (m Model) renderActivities() string {
    if len(m.activities) == 0 {
        return styles.EmptyState.Render("\n  No activities yet\n")
    }

    var lines []string
    for _, act := range m.activities {
        // Apply filter
        if m.filter != "" && !activityMatchesFilter(act, m.filter) {
            continue
        }

        isExpanded := m.expanded[act.ID]
        entry := m.renderEntry(act, isExpanded)
        lines = append(lines, entry)
    }

    return strings.Join(lines, "\n")
}

// renderEntry renders a single activity
func (m Model) renderEntry(act domain.Activity, expanded bool) string {
    var lines []string

    // Line 1: timestamp + tool + summary
    timestamp := styles.Timestamp.Render(act.FormattedTime())
    tool := renderToolTag(act.ToolName, act.Type)
    content := act.Content

    line1 := fmt.Sprintf("%s %s %s", timestamp, tool, content)
    lines = append(lines, line1)

    // Expanded details
    if expanded && act.CanExpand() {
        details := m.renderDetails(act)
        lines = append(lines, details)
    }

    return strings.Join(lines, "\n")
}

// renderToolTag renders the tool tag with appropriate color
func renderToolTag(toolName string, actType domain.ActivityType) string {
    if toolName == "" {
        switch actType {
        case domain.ActivityTypeMessage:
            return styles.ToolTagMessage.Render("[Msg]")
        case domain.ActivityTypeThinking:
            return styles.ToolTagThinking.Render("[Thinking...]")
        case domain.ActivityTypeUserPrompt:
            return styles.ToolTagUser.Render("[User]")
        case domain.ActivityTypeError:
            return styles.ToolTagError.Render("[Error]")
        default:
            return styles.ToolTagDefault.Render("[???]")
        }
    }

    // Color by tool category
    category := domain.GetToolCategory(toolName)
    tag := fmt.Sprintf("[%s]", toolName)

    switch category {
    case domain.ToolCategoryFile:
        return styles.ToolTagFile.Render(tag)
    case domain.ToolCategorySearch:
        return styles.ToolTagSearch.Render(tag)
    case domain.ToolCategoryCommand:
        return styles.ToolTagCommand.Render(tag)
    case domain.ToolCategoryWeb:
        return styles.ToolTagWeb.Render(tag)
    case domain.ToolCategoryAgent:
        return styles.ToolTagAgent.Render(tag)
    default:
        return styles.ToolTagDefault.Render(tag)
    }
}

// renderDetails renders expanded activity details
func (m Model) renderDetails(act domain.Activity) string {
    var lines []string
    indent := "    "

    switch act.ToolName {
    case "Edit", "Write":
        if act.Details.FilePath != "" {
            lines = append(lines, fmt.Sprintf("%sFile: %s", indent, act.Details.FilePath))
        }
        if act.Details.OldString != "" {
            old := truncate(act.Details.OldString, 60)
            lines = append(lines, styles.DiffRemoved.Render(fmt.Sprintf("%s- %s", indent, old)))
        }
        if act.Details.NewString != "" {
            new := truncate(act.Details.NewString, 60)
            lines = append(lines, styles.DiffAdded.Render(fmt.Sprintf("%s+ %s", indent, new)))
        }

    case "Bash":
        if act.Details.Command != "" {
            lines = append(lines, fmt.Sprintf("%s$ %s", indent, act.Details.Command))
        }
        if act.Details.Description != "" {
            lines = append(lines, fmt.Sprintf("%s> %s", indent, act.Details.Description))
        }

    case "Read":
        if act.Details.FilePath != "" {
            lines = append(lines, fmt.Sprintf("%sFile: %s", indent, act.Details.FilePath))
        }

    case "Task":
        if act.Details.SubagentType != "" {
            lines = append(lines, fmt.Sprintf("%sAgent: %s", indent, act.Details.SubagentType))
        }
    }

    if len(lines) == 0 {
        return ""
    }

    // Wrap in a box
    content := strings.Join(lines, "\n")
    return styles.DetailsBox.Render(content)
}

// truncate shortens a string with ellipsis
func truncate(s string, max int) string {
    s = strings.ReplaceAll(s, "\n", " ")
    if len(s) <= max {
        return s
    }
    return s[:max-3] + "..."
}

// activityMatchesFilter checks if activity matches filter
func activityMatchesFilter(act domain.Activity, filter string) bool {
    filter = strings.ToLower(filter)
    if strings.Contains(strings.ToLower(act.Content), filter) {
        return true
    }
    if strings.Contains(strings.ToLower(act.ToolName), filter) {
        return true
    }
    if strings.Contains(strings.ToLower(act.Details.FilePath), filter) {
        return true
    }
    return false
}
```

### View

```go
// internal/ui/components/logstream/view.go

package logstream

import (
    "fmt"

    "github.com/charmbracelet/lipgloss"

    "github.com/yourusername/ccm/internal/ui/styles"
)

// View renders the log stream
func (m Model) View() string {
    // Title bar
    title := fmt.Sprintf("LOG STREAM: %s", m.sessionID)
    if m.sessionID == "" {
        title = "LOG STREAM"
    }
    titleBar := styles.LogStreamTitle.Render(title)

    // Scroll indicator
    scrollInfo := ""
    if !m.autoScroll {
        scrollInfo = styles.ScrollIndicator.Render(" [PAUSED] ")
    }

    header := lipgloss.JoinHorizontal(lipgloss.Left, titleBar, scrollInfo)

    return lipgloss.JoinVertical(
        lipgloss.Left,
        header,
        m.viewport.View(),
    )
}
```

---

## Activity Bar Component

```go
// internal/ui/components/activitybar/bar.go

package activitybar

import (
    "fmt"
    "strings"

    tea "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/lipgloss"

    "github.com/yourusername/ccm/internal/ui/styles"
)

// Model represents the activity bar
type Model struct {
    width          int
    currentMessage string
    todoProgress   [2]int    // [completed, total]
    currentTodo    string
}

// New creates a new activity bar
func New() Model {
    return Model{}
}

// Init initializes the component
func (m Model) Init() tea.Cmd {
    return nil
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
    return m, nil
}

// SetWidth sets the component width
func (m Model) SetWidth(w int) Model {
    m.width = w
    return m
}

// SetCurrentMessage sets the current assistant message
func (m Model) SetCurrentMessage(msg string) Model {
    m.currentMessage = msg
    return m
}

// SetTodoProgress sets the todo progress
func (m Model) SetTodoProgress(completed, total int, current string) Model {
    m.todoProgress = [2]int{completed, total}
    m.currentTodo = current
    return m
}

// View renders the activity bar
func (m Model) View() string {
    var lines []string

    // Title
    lines = append(lines, styles.ActivityBarTitle.Render("CURRENT ACTIVITY"))
    lines = append(lines, styles.Separator.Render(strings.Repeat("─", m.width-4)))

    // Current message
    msg := m.currentMessage
    if msg == "" {
        msg = "Waiting for activity..."
    }
    if len(msg) > m.width-6 {
        msg = msg[:m.width-9] + "..."
    }
    lines = append(lines, fmt.Sprintf("  🤖 %s", msg))

    // Todo progress if available
    if m.todoProgress[1] > 0 {
        progress := m.renderProgress()
        lines = append(lines, "")
        lines = append(lines, fmt.Sprintf("  Todo: %s - %s", progress, m.currentTodo))
    }

    return styles.ActivityBar.Width(m.width).Render(
        strings.Join(lines, "\n"),
    )
}

// renderProgress renders the todo progress bar
func (m Model) renderProgress() string {
    completed := m.todoProgress[0]
    total := m.todoProgress[1]

    filled := completed * 5 / total
    empty := 5 - filled

    bar := "[" + strings.Repeat("■", filled) + strings.Repeat("░", empty) + "]"
    return fmt.Sprintf("%s %d/%d", bar, completed, total)
}
```

---

## Help Overlay Component

```go
// internal/ui/components/help/help.go

package help

import (
    tea "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/lipgloss"

    "github.com/yourusername/ccm/internal/ui/styles"
)

// Model represents the help overlay
type Model struct {
    width  int
    height int
}

// New creates a new help overlay
func New() Model {
    return Model{}
}

// Init initializes the component
func (m Model) Init() tea.Cmd {
    return nil
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
    return m, nil
}

// SetDimensions sets the overlay dimensions
func (m Model) SetDimensions(w, h int) Model {
    m.width = w
    m.height = h
    return m
}

// View renders the help overlay
func (m Model) View() string {
    content := `
                    Keyboard Shortcuts
  ─────────────────────────────────────────────────

  Navigation                    Actions
  ──────────                    ───────
  Tab        Next session       Enter    Expand entry
  Shift+Tab  Prev session       /        Search
  ↑/k        Scroll up          f        Fullscreen
  ↓/j        Scroll down        r        Refresh
  g          Go to top          q        Quit
  G          Go to bottom       ?        This help

                    Press any key to close
`

    box := styles.HelpBox.Render(content)

    // Center the box
    return lipgloss.Place(
        m.width,
        m.height,
        lipgloss.Center,
        lipgloss.Center,
        box,
        lipgloss.WithWhitespaceChars(" "),
        lipgloss.WithWhitespaceForeground(lipgloss.Color("#333333")),
    )
}
```

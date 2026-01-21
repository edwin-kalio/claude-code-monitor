# UI Component Specifications

## Component Overview

Each component follows the Bubbletea pattern with Model, Init, Update, and View methods.

```
internal/ui/components/
├── header/
│   └── header.go       # Header with ASCII logo and clock
├── processlist/
│   └── processlist.go  # Running agents list (scrollable)
├── logstream/
│   └── logstream.go    # Activity log stream
├── activitybar/
│   └── activitybar.go  # Current activity display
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
    "strings"
    "time"

    tea "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/lipgloss"

    "github.com/eduardolat/ccm/internal/ui/styles"
)

// ASCII art logo for CCM - Claude Code Monitor (compact 3-line design)
var logoLines = []string{
    "█▀▀ █▀▀ █▀▄▀█",
    "█▄▄ █▄▄ █ ▀ █",
    "─────────────",
}

// Compact logo for narrow terminals
var logoCompact = "◈ CCM"

// Model represents the header component
type Model struct {
    width     int
    clock     time.Time
    flashMsg  string      // Temporary flash message
    flashTime time.Time   // When flash was set
}

// New creates a new header model
func New() Model {
    return Model{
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

The header renders differently based on terminal width:

```go
// View renders the header
func (m Model) View() string {
    logoWidth := lipgloss.Width(logoLines[0])
    useFullLogo := m.width >= logoWidth+25 // Need space for clock and padding

    if useFullLogo {
        return m.renderFullLogo()
    }
    return m.renderCompactHeader()
}

// renderFullLogo renders the ANSI art logo with gradient colors
func (m Model) renderFullLogo() string {
    // Gradient colors from orange to coral (Claude-inspired)
    gradientColors := []lipgloss.Color{
        lipgloss.Color("#ff7b72"), // Coral
        lipgloss.Color("#ff8c66"), // Light coral
        lipgloss.Color("#ffa657"), // Orange
    }

    // Build colored logo
    var logoBuilder strings.Builder
    for i, line := range logoLines {
        colorIdx := i
        if colorIdx >= len(gradientColors) {
            colorIdx = len(gradientColors) - 1
        }
        coloredLine := lipgloss.NewStyle().
            Foreground(gradientColors[colorIdx]).
            Bold(true).
            Render(line)
        logoBuilder.WriteString(coloredLine)
        if i < len(logoLines)-1 {
            logoBuilder.WriteString("\n")
        }
    }
    logo := logoBuilder.String()

    // Right side: subtitle + clock + flash
    subtitle := lipgloss.NewStyle().
        Foreground(styles.Comment).
        Italic(true).
        Render("Claude Code Monitor")
    clock := styles.HeaderClock.Render(m.clock.Format("15:04:05"))

    flash := ""
    if m.flashMsg != "" {
        flash = styles.HeaderFlash.Render(m.flashMsg)
    }

    rightContent := lipgloss.JoinVertical(lipgloss.Right, "", subtitle, clock, flash)

    // Join logo and right content with calculated gap
    return styles.Header.Width(m.width).Render(
        lipgloss.JoinHorizontal(lipgloss.Top, logo, /* gap */, rightContent),
    )
}

// renderCompactHeader renders a compact header for narrow terminals
func (m Model) renderCompactHeader() string {
    logoStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#ffa657")).Bold(true)
    title := logoStyle.Render(logoCompact)
    clock := styles.HeaderClock.Render(m.clock.Format("15:04:05"))
    // ... standard horizontal layout
}
```

### Layout Modes

| Mode | Condition | Height | Content |
|------|-----------|--------|---------|
| Full | `width >= logoWidth + 25` | 4 lines | ASCII logo + subtitle + clock |
| Compact | `width < logoWidth + 25` | 1 line | `◈ CCM` + clock |

---

## Process List Component (Running Agents)

### Model

```go
// internal/ui/components/processlist/processlist.go

package processlist

import (
    "github.com/charmbracelet/bubbles/list"
    tea "github.com/charmbracelet/bubbletea"

    "github.com/eduardolat/ccm/internal/process"
    "github.com/eduardolat/ccm/internal/ui/styles"
)

// Model represents the process list component
type Model struct {
    list      list.Model
    processes []process.Process
    width     int
    height    int
}

// New creates a new process list
func New() Model {
    delegate := itemDelegate{}
    l := list.New([]list.Item{}, delegate, 0, 0)
    l.Title = "Running Agents"
    l.SetShowStatusBar(false)    // Disabled to save vertical space
    l.SetFilteringEnabled(true)  // Enable filtering with /
    l.SetShowHelp(false)
    l.SetShowPagination(true)    // Show pagination for scrolling indicator
    l.Styles.Title = styles.SessionListTitle

    return Model{list: l}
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
        case "enter":
            if item, ok := m.list.SelectedItem().(processItem); ok {
                return m, func() tea.Msg {
                    return SelectionMsg{Process: item.process}
                }
            }
        }
    }

    m.list, cmd = m.list.Update(msg)
    return m, cmd
}

// SetProcesses updates the process list
func (m Model) SetProcesses(processes []process.Process) Model {
    m.processes = processes
    items := make([]list.Item, len(processes))
    for i, p := range processes {
        items[i] = processItem{process: p}
    }
    m.list.SetItems(items)
    return m
}

// SetDimensions sets the component dimensions
func (m Model) SetDimensions(width, height int) Model {
    m.width = width
    m.height = height
    // Account for border (2) and ensure minimum height for list chrome
    // The list needs space for: title area (~2 lines) + pagination (~1 line)
    listWidth := width - 2
    listHeight := height - 2
    if listWidth < 10 {
        listWidth = 10
    }
    if listHeight < 5 {
        listHeight = 5
    }
    m.list.SetSize(listWidth, listHeight)
    return m
}

// SelectedProcess returns the currently selected process
func (m Model) SelectedProcess() *process.Process {
    if item, ok := m.list.SelectedItem().(processItem); ok {
        return &item.process
    }
    return nil
}

// SelectionMsg is sent when a process is selected
type SelectionMsg struct {
    Process process.Process
}
```

### Scrolling Behavior

The process list uses bubbles `list.Model` which provides built-in scrolling support:

| Key | Action |
|-----|--------|
| `↑` / `k` | Move selection up |
| `↓` / `j` | Move selection down |
| `PgUp` | Page up |
| `PgDn` | Page down |
| `g` / `Home` | Go to top |
| `G` / `End` | Go to bottom |

**Pagination Indicator**: When there are more items than fit in the visible area, a pagination indicator (e.g., `1/3`) appears showing the current page.

### Height Allocation

The list's internal height is allocated as:
- Title bar: ~2 lines
- Pagination indicator: ~1 line
- Available for items: remaining height

Minimum height safeguards ensure the list always has at least 5 lines for proper rendering.

### Item Delegate

```go
// internal/ui/components/processlist/processlist.go

// processItem implements list.Item for a process
type processItem struct {
    process process.Process
}

func (i processItem) Title() string {
    return i.process.Project
}

func (i processItem) Description() string {
    return fmt.Sprintf("PID: %d | CPU: %.1f%% | %s", i.process.PID, i.process.CPU, i.process.ElapsedStr)
}

func (i processItem) FilterValue() string {
    return i.process.Project + " " + i.process.WorkingDir
}

// itemDelegate handles rendering of process items
type itemDelegate struct{}

func (d itemDelegate) Height() int                             { return 1 }  // Single-line items for density
func (d itemDelegate) Spacing() int                            { return 0 }
func (d itemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
    i, ok := listItem.(processItem)
    if !ok {
        return
    }

    proc := i.process
    isSelected := index == m.Index()

    // Determine style based on CPU usage and selection
    var style lipgloss.Style
    if isSelected {
        style = styles.SessionItemSelected
    } else if proc.CPU > 10 {
        style = styles.SessionItemActive // Active/high CPU
    } else if proc.CPU > 1 {
        style = styles.SessionItemNormal // Normal
    } else {
        style = styles.SessionItemStale // Idle
    }

    // Status indicator based on CPU
    statusIcon := "◌" // idle
    if proc.CPU > 10 {
        statusIcon = "●" // active
    } else if proc.CPU > 1 {
        statusIcon = "○" // working
    }

    // Build the display line
    project := proc.Project
    if len(project) > 22 {
        project = project[:19] + "..."
    }

    elapsed := process.FormatElapsed(proc.ElapsedStr)
    if len(elapsed) > 12 {
        elapsed = elapsed[:12]
    }

    // Format: icon project (elapsed) cpu%
    line := fmt.Sprintf("%s %-22s %12s %5.1f%%", statusIcon, project, elapsed, proc.CPU)
    fmt.Fprint(w, style.Render(line))
}
```

### Visual States

| CPU Usage | Status Icon | Style |
|-----------|-------------|-------|
| > 10% | `●` (filled) | Active/highlighted |
| 1-10% | `○` (open) | Normal |
| < 1% | `◌` (dotted) | Idle/stale |

### View

```go
// View renders the process list
func (m Model) View() string {
    if len(m.processes) == 0 {
        empty := styles.EmptyState.
            Width(m.width - 4).
            Render("No Claude agents running\n\nStart Claude Code to see agents here")
        return styles.NormalBorder.
            Width(m.width).
            Height(m.height).
            Render(empty)
    }

    content := m.list.View()
    return styles.NormalBorder.
        Width(m.width).
        Height(m.height).
        Render(content)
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

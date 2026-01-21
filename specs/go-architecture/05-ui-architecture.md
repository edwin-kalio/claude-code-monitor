# Bubbletea UI Architecture

## Overview

The UI is built using Bubbletea's Elm architecture pattern: Model → Update → View. Each component is a standalone model that can be composed into the main application model.

## Elm Architecture in Bubbletea

```
┌──────────────────────────────────────────────────────────────┐
│                        User Input                             │
│                  (keyboard, mouse, resize)                    │
└──────────────────────────────────────────────────────────────┘
                              │
                              │ tea.Msg
                              ▼
┌──────────────────────────────────────────────────────────────┐
│                          Model                                │
│  ┌────────────┐  ┌────────────┐  ┌────────────┐             │
│  │   State    │  │    Sub-    │  │  Focused   │             │
│  │   Data     │  │  models    │  │  Component │             │
│  └────────────┘  └────────────┘  └────────────┘             │
└──────────────────────────────────────────────────────────────┘
                              │
                              │ Update(msg) → (Model, tea.Cmd)
                              ▼
┌──────────────────────────────────────────────────────────────┐
│                          View                                 │
│                   lipgloss.Render()                           │
└──────────────────────────────────────────────────────────────┘
                              │
                              │ string (rendered output)
                              ▼
┌──────────────────────────────────────────────────────────────┐
│                        Terminal                               │
└──────────────────────────────────────────────────────────────┘
```

---

## Main Application Model

```go
// internal/app/app.go

package app

import (
    "context"

    tea "github.com/charmbracelet/bubbletea"

    "github.com/yourusername/ccm/internal/config"
    "github.com/yourusername/ccm/internal/domain"
    "github.com/yourusername/ccm/internal/store"
    "github.com/yourusername/ccm/internal/ui/components/activitybar"
    "github.com/yourusername/ccm/internal/ui/components/header"
    "github.com/yourusername/ccm/internal/ui/components/help"
    "github.com/yourusername/ccm/internal/ui/components/logstream"
    "github.com/yourusername/ccm/internal/ui/components/sessionlist"
    "github.com/yourusername/ccm/internal/ui/styles"
)

// Model is the main application model
type Model struct {
    // Dependencies
    ctx    context.Context
    cancel context.CancelFunc
    store  store.Store
    cfg    *config.Config

    // Layout state
    width       int
    height      int
    displayMode domain.DisplayMode

    // Component models
    header      header.Model
    sessionList sessionlist.Model
    logStream   logstream.Model
    activityBar activitybar.Model
    helpOverlay help.Model

    // UI state
    focused     FocusedComponent
    showHelp    bool
    showSearch  bool
    filterText  string

    // Loading/error state
    loading bool
    err     error
}

// FocusedComponent indicates which component has focus
type FocusedComponent int

const (
    FocusSessionList FocusedComponent = iota
    FocusLogStream
    FocusSearch
)

// New creates a new application model
func New(ctx context.Context, st store.Store, cfg *config.Config) Model {
    ctx, cancel := context.WithCancel(ctx)

    return Model{
        ctx:         ctx,
        cancel:      cancel,
        store:       st,
        cfg:         cfg,
        displayMode: domain.DisplayModeDashboard,
        focused:     FocusSessionList,
        loading:     true,

        header:      header.New(),
        sessionList: sessionlist.New(),
        logStream:   logstream.New(),
        activityBar: activitybar.New(),
        helpOverlay: help.New(),
    }
}

// Init initializes the application
func (m Model) Init() tea.Cmd {
    return tea.Batch(
        m.header.Init(),
        listenForStoreEvents(m.store),
        tickEverySecond(), // For clock updates
    )
}
```

---

## Update Logic

```go
// internal/app/update.go

package app

import (
    tea "github.com/charmbracelet/bubbletea"

    "github.com/yourusername/ccm/internal/domain"
    "github.com/yourusername/ccm/internal/store"
    "github.com/yourusername/ccm/internal/ui/components/sessionlist"
    "github.com/yourusername/ccm/internal/ui/components/logstream"
)

// Update handles all messages
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    var cmds []tea.Cmd

    switch msg := msg.(type) {
    // Window resize
    case tea.WindowSizeMsg:
        return m.handleResize(msg)

    // Keyboard input
    case tea.KeyMsg:
        return m.handleKey(msg)

    // Store events
    case StoreEventMsg:
        return m.handleStoreEvent(msg)

    // Clock tick
    case TickMsg:
        m.header, _ = m.header.Update(msg)
        cmds = append(cmds, tickEverySecond())

    // Component-specific messages
    case sessionlist.SelectionMsg:
        m.store.SetActiveSession(msg.SessionID)
        m.logStream = m.logStream.SetSession(msg.SessionID, m.store.GetActivities(msg.SessionID))

    case logstream.ScrollMsg:
        m.logStream, _ = m.logStream.Update(msg)
    }

    return m, tea.Batch(cmds...)
}

// handleResize handles window resize
func (m Model) handleResize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
    m.width = msg.Width
    m.height = msg.Height

    // Calculate layout dimensions
    headerHeight := 1
    activityBarHeight := 4
    contentHeight := m.height - headerHeight - activityBarHeight - 2 // borders

    // Session list width: 35 chars or 30% of width, whichever is smaller
    sessionListWidth := min(35, m.width*30/100)
    logStreamWidth := m.width - sessionListWidth - 1 // -1 for border

    // In single mode, log stream takes full width
    if m.displayMode == domain.DisplayModeSingle {
        sessionListWidth = 0
        logStreamWidth = m.width
    }

    // Update component dimensions
    m.header = m.header.SetWidth(m.width)
    m.sessionList = m.sessionList.SetDimensions(sessionListWidth, contentHeight)
    m.logStream = m.logStream.SetDimensions(logStreamWidth, contentHeight)
    m.activityBar = m.activityBar.SetWidth(m.width)
    m.helpOverlay = m.helpOverlay.SetDimensions(m.width, m.height)

    return m, nil
}

// handleKey handles keyboard input
func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
    // Global keys (work regardless of focus)
    switch msg.String() {
    case "q", "ctrl+c":
        m.cancel()
        return m, tea.Quit

    case "?":
        m.showHelp = !m.showHelp
        return m, nil

    case "esc":
        if m.showHelp {
            m.showHelp = false
            return m, nil
        }
        if m.showSearch {
            m.showSearch = false
            m.filterText = ""
            return m, nil
        }

    case "/":
        m.showSearch = true
        m.focused = FocusSearch
        return m, nil

    case "f":
        // Toggle fullscreen log
        if m.displayMode == domain.DisplayModeDashboard {
            m.displayMode = domain.DisplayModeSingle
        } else {
            m.displayMode = domain.DisplayModeDashboard
        }
        return m.handleResize(tea.WindowSizeMsg{Width: m.width, Height: m.height})

    case "tab":
        // Switch focus
        if m.focused == FocusSessionList {
            m.focused = FocusLogStream
        } else {
            m.focused = FocusSessionList
        }
        return m, nil

    case "shift+tab":
        // Switch focus backwards
        if m.focused == FocusLogStream {
            m.focused = FocusSessionList
        } else {
            m.focused = FocusLogStream
        }
        return m, nil
    }

    // Focus-specific keys
    var cmd tea.Cmd
    switch m.focused {
    case FocusSessionList:
        m.sessionList, cmd = m.sessionList.Update(msg)
    case FocusLogStream:
        m.logStream, cmd = m.logStream.Update(msg)
    case FocusSearch:
        // Handle search input
        m, cmd = m.handleSearchInput(msg)
    }

    return m, cmd
}

// handleStoreEvent handles store events
func (m Model) handleStoreEvent(msg StoreEventMsg) (tea.Model, tea.Cmd) {
    switch msg.Event.Type {
    case store.StoreEventSessionAdded, store.StoreEventSessionRemoved, store.StoreEventSessionUpdated:
        // Refresh session list
        sessions := m.store.GetSessions()
        m.sessionList = m.sessionList.SetSessions(sessions)
        m.loading = false

    case store.StoreEventActivityAdded:
        // Refresh log stream if this is the active session
        if activeSession := m.store.GetActiveSession(); activeSession != nil {
            if msg.Event.SessionID == activeSession.ID {
                activities := m.store.GetActivities(msg.Event.SessionID)
                m.logStream = m.logStream.AddActivity(*msg.Event.Activity)

                // Update activity bar
                if msg.Event.Activity.Type == domain.ActivityTypeMessage {
                    m.activityBar = m.activityBar.SetCurrentMessage(msg.Event.Activity.Content)
                }
            }
        }

    case store.StoreEventActiveSessionChanged:
        activities := m.store.GetActivities(msg.Event.SessionID)
        m.logStream = m.logStream.SetSession(msg.Event.SessionID, activities)

    case store.StoreEventError:
        state := m.store.GetState()
        m.err = state.Error
    }

    // Continue listening
    return m, listenForStoreEvents(m.store)
}

// handleSearchInput handles search text input
func (m Model) handleSearchInput(msg tea.KeyMsg) (Model, tea.Cmd) {
    switch msg.String() {
    case "enter":
        m.showSearch = false
        m.focused = FocusLogStream
        m.logStream = m.logStream.SetFilter(m.filterText)
        return m, nil

    case "backspace":
        if len(m.filterText) > 0 {
            m.filterText = m.filterText[:len(m.filterText)-1]
        }

    default:
        if len(msg.String()) == 1 {
            m.filterText += msg.String()
        }
    }

    return m, nil
}
```

---

## View Rendering

```go
// internal/app/view.go

package app

import (
    "github.com/charmbracelet/lipgloss"

    "github.com/yourusername/ccm/internal/ui/styles"
)

// View renders the application
func (m Model) View() string {
    if m.width == 0 || m.height == 0 {
        return "Initializing..."
    }

    // Show help overlay if active
    if m.showHelp {
        return m.helpOverlay.View()
    }

    // Build main layout
    var content string
    switch m.displayMode {
    case domain.DisplayModeDashboard:
        content = m.renderDashboard()
    case domain.DisplayModeSingle:
        content = m.renderSingle()
    case domain.DisplayModeCompact:
        content = m.renderCompact()
    }

    // Compose full view
    return lipgloss.JoinVertical(
        lipgloss.Left,
        m.header.View(),
        content,
        m.activityBar.View(),
        m.renderStatusLine(),
    )
}

// renderDashboard renders the split-pane dashboard
func (m Model) renderDashboard() string {
    // Session list with focus indication
    sessionList := m.sessionList.View()
    if m.focused == FocusSessionList {
        sessionList = styles.FocusedBorder.Render(sessionList)
    } else {
        sessionList = styles.NormalBorder.Render(sessionList)
    }

    // Log stream with focus indication
    logStream := m.logStream.View()
    if m.focused == FocusLogStream {
        logStream = styles.FocusedBorder.Render(logStream)
    } else {
        logStream = styles.NormalBorder.Render(logStream)
    }

    // Join horizontally
    return lipgloss.JoinHorizontal(
        lipgloss.Top,
        sessionList,
        logStream,
    )
}

// renderSingle renders full-screen log stream
func (m Model) renderSingle() string {
    logStream := m.logStream.View()
    return styles.FocusedBorder.Render(logStream)
}

// renderCompact renders minimal view
func (m Model) renderCompact() string {
    // Compact session list only
    return m.sessionList.ViewCompact()
}

// renderStatusLine renders the bottom status/shortcut line
func (m Model) renderStatusLine() string {
    if m.showSearch {
        return styles.SearchBar.Render(
            lipgloss.JoinHorizontal(
                lipgloss.Left,
                "Search: ",
                m.filterText,
                styles.Cursor.Render("█"),
            ),
        )
    }

    shortcuts := []string{
        "[Tab] Switch",
        "[Enter] Expand",
        "[/] Search",
        "[f] Fullscreen",
        "[?] Help",
        "[q] Quit",
    }

    return styles.StatusLine.Render(
        lipgloss.JoinHorizontal(
            lipgloss.Left,
            shortcuts...,
        ),
    )
}
```

---

## Messages

```go
// internal/app/messages.go

package app

import (
    "time"

    tea "github.com/charmbracelet/bubbletea"

    "github.com/yourusername/ccm/internal/store"
)

// StoreEventMsg wraps store events for Bubbletea
type StoreEventMsg struct {
    Event store.StoreEvent
}

// TickMsg is sent every second for clock updates
type TickMsg time.Time

// ErrorMsg indicates an error occurred
type ErrorMsg struct {
    Err error
}

func (e ErrorMsg) Error() string {
    return e.Err.Error()
}
```

---

## Commands

```go
// internal/app/commands.go

package app

import (
    "time"

    tea "github.com/charmbracelet/bubbletea"

    "github.com/yourusername/ccm/internal/store"
)

// listenForStoreEvents returns a command that listens for store events
func listenForStoreEvents(st store.Store) tea.Cmd {
    return func() tea.Msg {
        ch := st.Subscribe()
        event := <-ch
        return StoreEventMsg{Event: event}
    }
}

// tickEverySecond returns a command that ticks every second
func tickEverySecond() tea.Cmd {
    return tea.Tick(time.Second, func(t time.Time) tea.Msg {
        return TickMsg(t)
    })
}
```

---

## Component Communication

Components communicate through the parent model using messages:

```
┌─────────────────────────────────────────────────────────────────┐
│                          Main Model                              │
│                                                                  │
│  ┌──────────────┐    SessionSelected    ┌──────────────┐       │
│  │ SessionList  │ ─────────────────────▶│  LogStream   │       │
│  │              │                        │              │       │
│  │ - sessions   │                        │ - activities │       │
│  │ - selected   │                        │ - filter     │       │
│  └──────────────┘                        └──────────────┘       │
│         │                                       │                │
│         │ SelectionMsg                          │ ScrollMsg      │
│         ▼                                       ▼                │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │                       Update()                            │   │
│  │  - Route messages to appropriate component                │   │
│  │  - Update store when needed                               │   │
│  │  - Trigger dependent component updates                    │   │
│  └──────────────────────────────────────────────────────────┘   │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## Entry Point

```go
// cmd/ccm/main.go

package main

import (
    "context"
    "fmt"
    "os"

    tea "github.com/charmbracelet/bubbletea"
    "github.com/spf13/cobra"

    "github.com/yourusername/ccm/internal/app"
    "github.com/yourusername/ccm/internal/config"
    "github.com/yourusername/ccm/internal/store"
    "github.com/yourusername/ccm/internal/watcher"
)

func main() {
    rootCmd := &cobra.Command{
        Use:   "ccm",
        Short: "Claude Code Monitor - Monitor Claude Code sessions in real-time",
        RunE:  run,
    }

    rootCmd.Flags().String("session", "", "Focus on specific session ID")
    rootCmd.Flags().String("project", "", "Filter to specific project path")
    rootCmd.Flags().String("theme", "dark", "Color theme (dark/light)")

    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}

func run(cmd *cobra.Command, args []string) error {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    // Load configuration
    cfg, err := config.Load()
    if err != nil {
        return fmt.Errorf("failed to load config: %w", err)
    }

    // Create store
    st := store.NewMemoryStore(store.MemoryStoreConfig{})

    // Create and start watcher
    w, err := watcher.NewFSWatcher(watcher.FSWatcherConfig{})
    if err != nil {
        return fmt.Errorf("failed to create watcher: %w", err)
    }

    events, err := w.Watch(ctx)
    if err != nil {
        return fmt.Errorf("failed to start watching: %w", err)
    }

    // Bridge watcher events to store
    go func() {
        for event := range events {
            st.HandleEvent(event)
        }
    }()

    // Create and run application
    p := tea.NewProgram(
        app.New(ctx, st, cfg),
        tea.WithAltScreen(),
        tea.WithMouseCellMotion(),
    )

    if _, err := p.Run(); err != nil {
        return fmt.Errorf("error running program: %w", err)
    }

    return nil
}
```

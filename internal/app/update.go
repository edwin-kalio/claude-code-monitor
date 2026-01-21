package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eduardolat/ccm/internal/domain"
	"github.com/eduardolat/ccm/internal/store"
	"github.com/eduardolat/ccm/internal/ui/components/header"
	"github.com/eduardolat/ccm/internal/ui/components/sessionlist"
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
	case header.TickMsg:
		var cmd tea.Cmd
		m.header, cmd = m.header.Update(msg)
		cmds = append(cmds, cmd, tickEverySecond())

	// Component-specific messages
	case sessionlist.SelectionMsg:
		m.activeSessionID = msg.Session.ID
		activities := m.store.GetActivities(msg.Session.ID)
		m.logStream = m.logStream.SetActivities(activities)
	}

	return m, tea.Batch(cmds...)
}

// handleResize handles window resize
func (m Model) handleResize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	m.width = msg.Width
	m.height = msg.Height

	// Calculate layout dimensions
	headerHeight := 1
	activityBarHeight := 3
	statusLineHeight := 1
	contentHeight := m.height - headerHeight - activityBarHeight - statusLineHeight - 2 // borders

	// Session list width: 35 chars or 30% of width, whichever is smaller
	sessionListWidth := min(35, m.width*30/100)
	logStreamWidth := m.width - sessionListWidth - 1 // -1 for separator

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
	// Help overlay gets priority
	if m.showHelp {
		switch msg.String() {
		case "q", "esc", "?":
			m.showHelp = false
			return m, nil
		}
		return m, nil
	}

	// Global keys (work regardless of focus)
	switch msg.String() {
	case "q", "ctrl+c":
		m.cancel()
		return m, tea.Quit

	case "?", "h":
		m.showHelp = true
		return m, nil

	case "esc":
		if m.showSearch {
			m.showSearch = false
			m.filterText = ""
			m.logStream = m.logStream.SetFilter("")
			return m, nil
		}

	case "/":
		m.showSearch = true
		m.focused = FocusSearch
		return m, nil

	case "1":
		m.displayMode = domain.DisplayModeDashboard
		return m.handleResize(tea.WindowSizeMsg{Width: m.width, Height: m.height})

	case "2":
		m.displayMode = domain.DisplayModeSingle
		return m.handleResize(tea.WindowSizeMsg{Width: m.width, Height: m.height})

	case "3":
		m.displayMode = domain.DisplayModeCompact
		return m.handleResize(tea.WindowSizeMsg{Width: m.width, Height: m.height})

	case "tab":
		// Switch focus
		if m.focused == FocusSessionList {
			m.focused = FocusLogStream
			m.sessionList = m.sessionList.Blur()
			m.logStream = m.logStream.Focus()
		} else {
			m.focused = FocusSessionList
			m.logStream = m.logStream.Blur()
			m.sessionList = m.sessionList.Focus()
		}
		return m, nil

	case "shift+tab":
		// Switch focus backwards
		if m.focused == FocusLogStream {
			m.focused = FocusSessionList
			m.logStream = m.logStream.Blur()
			m.sessionList = m.sessionList.Focus()
		} else {
			m.focused = FocusLogStream
			m.sessionList = m.sessionList.Blur()
			m.logStream = m.logStream.Focus()
		}
		return m, nil

	case "r":
		// Refresh - trigger a flash message
		m.header = m.header.Flash("Refreshing...")
		return m, nil

	case "t":
		// Toggle theme
		m.header = m.header.Flash("Theme toggled")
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

		// Update activity bar
		activities := m.store.GetActivities(m.activeSessionID)
		m.activityBar = m.activityBar.SetStats(sessions, activities)

	case store.StoreEventActivityAdded:
		// Refresh log stream if this is the active session
		if msg.Event.SessionID == m.activeSessionID {
			activities := m.store.GetActivities(msg.Event.SessionID)
			m.logStream = m.logStream.SetActivities(activities)
		}

		// Update activity bar
		sessions := m.store.GetSessions()
		activities := m.store.GetActivities(m.activeSessionID)
		m.activityBar = m.activityBar.SetStats(sessions, activities)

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

	case "esc":
		m.showSearch = false
		m.focused = FocusLogStream
		m.filterText = ""
		m.logStream = m.logStream.SetFilter("")
		return m, nil

	case "backspace":
		if len(m.filterText) > 0 {
			m.filterText = m.filterText[:len(m.filterText)-1]
		}

	default:
		// Only append printable characters
		if len(msg.String()) == 1 {
			m.filterText += msg.String()
		}
	}

	return m, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

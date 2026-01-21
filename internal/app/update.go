package app

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eduardolat/ccm/internal/domain"
	"github.com/eduardolat/ccm/internal/store"
	"github.com/eduardolat/ccm/internal/ui/components/header"
	"github.com/eduardolat/ccm/internal/ui/components/processlist"
	"github.com/eduardolat/ccm/pkg/claude"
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

	// Process scan results
	case ProcessesMsg:
		return m.handleProcesses(msg)

	// Clock tick
	case header.TickMsg:
		var cmd tea.Cmd
		m.header, cmd = m.header.Update(msg)
		// Also refresh activity bar every second to catch any missed events
		m = m.refreshActivityBar()
		cmds = append(cmds, cmd, tickEverySecond())

	// Component-specific messages
	case processlist.SelectionMsg:
		// When a process is selected, try to find its session in the store
		m.activeSessionID = "" // Clear for now

		// Encode the process working directory the same way Claude does
		processEncodedPath := claude.EncodePath(msg.Process.WorkingDir)

		// Try to match by encoded path (exact match or prefix match)
		sessions := m.store.GetSessions()
		var bestMatch *domain.Session
		var bestMatchLen int

		for i := range sessions {
			s := &sessions[i]
			// Exact match on encoded path
			if s.EncodedPath == processEncodedPath {
				bestMatch = s
				break
			}
			// Prefix match: session path is a prefix of process path
			// This handles cases where process is in a subdirectory
			if strings.HasPrefix(processEncodedPath, s.EncodedPath) {
				if len(s.EncodedPath) > bestMatchLen {
					bestMatch = s
					bestMatchLen = len(s.EncodedPath)
				}
			}
		}

		if bestMatch != nil {
			m.activeSessionID = bestMatch.ID
			// Load historical activities from the JSONL file
			return m, loadHistoricalActivities(bestMatch.ID, bestMatch.JSONLPath, 500)
		}

	// Historical activities loaded
	case HistoricalActivitiesMsg:
		if msg.Err == nil && msg.SessionID == m.activeSessionID {
			m.logStream = m.logStream.SetActivities(msg.Activities)
		}
	}

	return m, tea.Batch(cmds...)
}

// handleProcesses handles the process scan results
func (m Model) handleProcesses(msg ProcessesMsg) (tea.Model, tea.Cmd) {
	if msg.Err != nil {
		m.err = msg.Err
		return m, scanProcessesPeriodically(m.scanner)
	}

	hadNoProcesses := len(m.processes) == 0
	m.processes = msg.Processes
	m.processList = m.processList.SetProcesses(msg.Processes)
	m.loading = false

	// Refresh activity bar with current sessions (handles race condition on startup)
	m = m.refreshActivityBar()

	// Auto-select first process if we didn't have any before
	if hadNoProcesses && len(msg.Processes) > 0 && m.activeSessionID == "" {
		// Trigger selection for the first process
		proc := msg.Processes[0]
		processEncodedPath := claude.EncodePath(proc.WorkingDir)

		sessions := m.store.GetSessions()
		var bestMatch *domain.Session
		var bestMatchLen int

		for i := range sessions {
			s := &sessions[i]
			if s.EncodedPath == processEncodedPath {
				bestMatch = s
				break
			}
			if strings.HasPrefix(processEncodedPath, s.EncodedPath) {
				if len(s.EncodedPath) > bestMatchLen {
					bestMatch = s
					bestMatchLen = len(s.EncodedPath)
				}
			}
		}

		if bestMatch != nil {
			m.activeSessionID = bestMatch.ID
			return m, tea.Batch(
				loadHistoricalActivities(bestMatch.ID, bestMatch.JSONLPath, 500),
				scanProcessesPeriodically(m.scanner),
			)
		}
	}

	// Continue scanning periodically
	return m, scanProcessesPeriodically(m.scanner)
}

// handleResize handles window resize
func (m Model) handleResize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	m.width = msg.Width
	m.height = msg.Height

	// Calculate layout dimensions
	// Full logo needs 3 lines + 1 for padding, compact mode needs 1 line
	logoWidth := 15 // Width of ASCII art logo
	headerHeight := 1
	if m.width >= logoWidth+25 {
		headerHeight = 4 // 3 lines of logo + 1 padding
	}
	activityBarHeight := 3
	statusLineHeight := 1
	contentHeight := m.height - headerHeight - activityBarHeight - statusLineHeight - 2 // borders

	// Process list width: 45 chars or 35% of width, whichever is smaller
	processListWidth := min(45, m.width*35/100)
	logStreamWidth := m.width - processListWidth - 1 // -1 for separator

	// In single mode, log stream takes full width
	if m.displayMode == domain.DisplayModeSingle {
		processListWidth = 0
		logStreamWidth = m.width
	}

	// Update component dimensions
	m.header = m.header.SetWidth(m.width)
	m.processList = m.processList.SetDimensions(processListWidth, contentHeight)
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
		if m.focused == FocusProcessList {
			m.focused = FocusLogStream
			m.processList = m.processList.Blur()
			m.logStream = m.logStream.Focus()
		} else {
			m.focused = FocusProcessList
			m.logStream = m.logStream.Blur()
			m.processList = m.processList.Focus()
		}
		return m, nil

	case "shift+tab":
		// Switch focus backwards
		if m.focused == FocusLogStream {
			m.focused = FocusProcessList
			m.logStream = m.logStream.Blur()
			m.processList = m.processList.Focus()
		} else {
			m.focused = FocusLogStream
			m.processList = m.processList.Blur()
			m.logStream = m.logStream.Focus()
		}
		return m, nil

	case "r":
		// Refresh - scan processes immediately
		m.header = m.header.Flash("Refreshing...")
		return m, scanProcesses(m.scanner)

	case "t":
		// Toggle theme
		m.header = m.header.Flash("Theme toggled")
		return m, nil
	}

	// Focus-specific keys
	var cmd tea.Cmd
	switch m.focused {
	case FocusProcessList:
		m.processList, cmd = m.processList.Update(msg)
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
		m.loading = false

	case store.StoreEventActivityAdded:
		// Refresh log stream if this is the active session
		if msg.Event.SessionID == m.activeSessionID {
			activities := m.store.GetActivities(msg.Event.SessionID)
			m.logStream = m.logStream.SetActivities(activities)
		}

	case store.StoreEventError:
		state := m.store.GetState()
		m.err = state.Error
	}

	// Update activity bar with current stats
	m = m.refreshActivityBar()

	// Continue listening
	return m, listenForStoreEvents(m.store)
}

// refreshActivityBar updates the activity bar with current store data
func (m Model) refreshActivityBar() Model {
	sessions := m.store.GetSessions()
	var activities []domain.Activity
	if m.activeSessionID != "" {
		activities = m.store.GetActivities(m.activeSessionID)
	}
	// Debug: write to file
	if m.cfg.DebugMode {
		f, _ := os.OpenFile("/tmp/ccm-debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if f != nil {
			fmt.Fprintf(f, "refreshActivityBar: sessions=%d, activeSessionID=%s\n", len(sessions), m.activeSessionID)
			f.Close()
		}
	}
	m.activityBar = m.activityBar.SetStats(sessions, activities)
	return m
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

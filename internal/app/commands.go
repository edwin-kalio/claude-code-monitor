package app

import (
	"bufio"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eduardolat/ccm/internal/domain"
	"github.com/eduardolat/ccm/internal/parser"
	"github.com/eduardolat/ccm/internal/process"
	"github.com/eduardolat/ccm/internal/store"
	"github.com/eduardolat/ccm/internal/ui/components/header"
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
		return header.TickMsg(t)
	})
}

// ProcessesMsg contains the list of running processes
type ProcessesMsg struct {
	Processes []process.Process
	Err       error
}

// scanProcesses scans for running Claude processes
func scanProcesses(scanner *process.Scanner) tea.Cmd {
	return func() tea.Msg {
		procs, err := scanner.Scan()
		return ProcessesMsg{Processes: procs, Err: err}
	}
}

// scanProcessesPeriodically returns a command that scans processes every 2 seconds
func scanProcessesPeriodically(scanner *process.Scanner) tea.Cmd {
	return tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
		procs, err := scanner.Scan()
		return ProcessesMsg{Processes: procs, Err: err}
	})
}

// HistoricalActivitiesMsg contains historical activities for a session
type HistoricalActivitiesMsg struct {
	SessionID  string
	Activities []domain.Activity
	Err        error
}

// loadHistoricalActivities loads historical activities from a JSONL file
func loadHistoricalActivities(sessionID, jsonlPath string, limit int) tea.Cmd {
	return func() tea.Msg {
		file, err := os.Open(jsonlPath)
		if err != nil {
			return HistoricalActivitiesMsg{SessionID: sessionID, Err: err}
		}
		defer file.Close()

		var activities []domain.Activity
		p := parser.NewJSONLParser()

		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024) // 1MB max line
		for scanner.Scan() {
			line := scanner.Bytes()
			acts, _, err := p.ParseLine(line)
			if err != nil {
				continue // Skip unparseable lines
			}
			activities = append(activities, acts...)
		}

		// If we have more than limit, take the most recent ones
		if limit > 0 && len(activities) > limit {
			activities = activities[len(activities)-limit:]
		}

		return HistoricalActivitiesMsg{
			SessionID:  sessionID,
			Activities: activities,
			Err:        scanner.Err(),
		}
	}
}

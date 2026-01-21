// Package processlist provides the process list UI component
package processlist

import (
	"fmt"
	"io"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eduardolat/ccm/internal/process"
	"github.com/eduardolat/ccm/internal/ui/styles"
)

// SelectionMsg is sent when a process is selected
type SelectionMsg struct {
	Process process.Process
}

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

func (d itemDelegate) Height() int                             { return 1 }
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

	// Build the display
	project := proc.Project
	if len(project) > 22 {
		project = project[:19] + "..."
	}

	// Format elapsed time
	elapsed := process.FormatElapsed(proc.ElapsedStr)
	if len(elapsed) > 12 {
		elapsed = elapsed[:12]
	}

	// Format: icon project (elapsed) cpu%
	line := fmt.Sprintf("%s %-22s %12s %5.1f%%", statusIcon, project, elapsed, proc.CPU)

	fmt.Fprint(w, style.Render(line))
}

// Model represents the process list component
type Model struct {
	list      list.Model
	processes []process.Process
	width     int
	height    int
}

// New creates a new process list model
func New() Model {
	delegate := itemDelegate{}
	l := list.New([]list.Item{}, delegate, 0, 0)
	l.Title = "Running Agents"
	l.SetShowStatusBar(false) // Disabled to save vertical space
	l.SetFilteringEnabled(true)
	l.SetShowHelp(false)
	l.SetShowPagination(true) // Show pagination for scrolling indicator
	l.Styles.Title = styles.SessionListTitle

	return Model{
		list: l,
	}
}

// Init initializes the process list
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	// Track the previous index to detect navigation
	prevIndex := m.list.Index()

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
	cmds = append(cmds, cmd)

	// If the selection changed, emit a SelectionMsg
	newIndex := m.list.Index()
	if newIndex != prevIndex {
		if item, ok := m.list.SelectedItem().(processItem); ok {
			cmds = append(cmds, func() tea.Msg {
				return SelectionMsg{Process: item.process}
			})
		}
	}

	return m, tea.Batch(cmds...)
}

// SetProcesses updates the process list
func (m Model) SetProcesses(processes []process.Process) Model {
	m.processes = processes
	items := make([]list.Item, len(processes))
	for i, p := range processes {
		items[i] = processItem{process: p}
	}
	m.list.SetItems(items)

	// Keep current selection if valid, otherwise select first item
	if len(processes) > 0 && m.list.Index() >= len(processes) {
		m.list.Select(0)
	}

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

// SelectedIndex returns the current selection index
func (m Model) SelectedIndex() int {
	return m.list.Index()
}

// SetSelectedIndex sets the selection index
func (m Model) SetSelectedIndex(index int) Model {
	m.list.Select(index)
	return m
}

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

// Focus sets focus on the list
func (m Model) Focus() Model {
	return m
}

// Blur removes focus from the list
func (m Model) Blur() Model {
	return m
}

// Count returns the number of processes
func (m Model) Count() int {
	return len(m.processes)
}

// ActiveCount returns number of processes with high CPU
func (m Model) ActiveCount() int {
	count := 0
	for _, p := range m.processes {
		if p.CPU > 10 {
			count++
		}
	}
	return count
}

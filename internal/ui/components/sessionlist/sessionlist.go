// Package sessionlist provides the session list UI component
package sessionlist

import (
	"fmt"
	"io"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eduardolat/ccm/internal/domain"
	"github.com/eduardolat/ccm/internal/ui/styles"
)

// SelectionMsg is sent when a session is selected
type SelectionMsg struct {
	Session domain.Session
}

// sessionItem implements list.Item for a session
type sessionItem struct {
	session domain.Session
}

func (i sessionItem) Title() string {
	return i.session.DisplayName
}

func (i sessionItem) Description() string {
	status := i.session.ActivityStatus()
	statusStr := ""
	switch status {
	case domain.StatusActive:
		statusStr = "● Active"
	case domain.StatusIdle:
		statusStr = "○ Idle"
	case domain.StatusStale:
		statusStr = "◌ Stale"
	}

	tokens := i.session.TokenUsage.FormattedOutput()
	return fmt.Sprintf("%s | %s tokens | %s", statusStr, tokens, i.session.Branch)
}

func (i sessionItem) FilterValue() string {
	return i.session.DisplayName + " " + i.session.Branch + " " + i.session.ProjectPath
}

// itemDelegate handles rendering of session items
type itemDelegate struct{}

func (d itemDelegate) Height() int                             { return 2 }
func (d itemDelegate) Spacing() int                            { return 0 }
func (d itemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(sessionItem)
	if !ok {
		return
	}

	session := i.session
	isSelected := index == m.Index()

	// Determine style based on status and selection
	status := session.ActivityStatus()
	var style lipgloss.Style

	if isSelected {
		style = styles.SessionItemSelected
	} else {
		switch status {
		case domain.StatusActive:
			style = styles.SessionItemActive
		case domain.StatusStale:
			style = styles.SessionItemStale
		default:
			style = styles.SessionItemNormal
		}
	}

	// Status indicator
	statusIcon := "○"
	switch status {
	case domain.StatusActive:
		statusIcon = "●"
	case domain.StatusStale:
		statusIcon = "◌"
	}

	// Build the display
	title := session.DisplayName
	if len(title) > 25 {
		title = title[:22] + "..."
	}

	// Format: icon name (branch) tokens
	branch := session.Branch
	if len(branch) > 15 {
		branch = branch[:12] + "..."
	}

	tokens := session.TokenUsage.FormattedOutput()
	line := fmt.Sprintf("%s %s (%s) %s", statusIcon, title, branch, tokens)

	fmt.Fprint(w, style.Render(line))
}

// Model represents the session list component
type Model struct {
	list     list.Model
	sessions []domain.Session
	width    int
	height   int
}

// New creates a new session list model
func New() Model {
	delegate := itemDelegate{}
	l := list.New([]list.Item{}, delegate, 0, 0)
	l.Title = "Sessions"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.SetShowHelp(false)
	l.Styles.Title = styles.SessionListTitle

	return Model{
		list: l,
	}
}

// Init initializes the session list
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
			if item, ok := m.list.SelectedItem().(sessionItem); ok {
				return m, func() tea.Msg {
					return SelectionMsg{Session: item.session}
				}
			}
		}
	}

	m.list, cmd = m.list.Update(msg)
	return m, cmd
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
func (m Model) SetDimensions(width, height int) Model {
	m.width = width
	m.height = height
	m.list.SetSize(width-2, height-2) // Account for border
	return m
}

// SelectedSession returns the currently selected session
func (m Model) SelectedSession() *domain.Session {
	if item, ok := m.list.SelectedItem().(sessionItem); ok {
		return &item.session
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

// View renders the session list
func (m Model) View() string {
	if len(m.sessions) == 0 {
		empty := styles.EmptyState.
			Width(m.width - 4).
			Render("No sessions found\n\nStart Claude Code to see sessions here")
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
	// bubbles/list doesn't have explicit focus, but we can update styling
	return m
}

// Blur removes focus from the list
func (m Model) Blur() Model {
	return m
}

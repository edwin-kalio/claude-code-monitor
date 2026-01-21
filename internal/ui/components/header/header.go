// Package header provides the header UI component
package header

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eduardolat/ccm/internal/ui/styles"
)

// Model represents the header component
type Model struct {
	width     int
	title     string
	clock     time.Time
	flashMsg  string    // Temporary flash message
	flashTime time.Time // When flash was set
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

// View renders the header
func (m Model) View() string {
	title := styles.HeaderTitle.Render(m.title)
	clock := styles.HeaderClock.Render(m.clock.Format("15:04:05"))

	// Flash message in middle
	middle := ""
	if m.flashMsg != "" {
		middle = styles.HeaderFlash.Render(m.flashMsg)
	}

	// Calculate spacing
	titleWidth := lipgloss.Width(title)
	clockWidth := lipgloss.Width(clock)
	middleWidth := lipgloss.Width(middle)

	gap := m.width - titleWidth - clockWidth - middleWidth - 4 // -4 for padding
	if gap < 0 {
		gap = 1
	}

	leftPad := ""
	rightPad := ""
	if middle != "" {
		leftPad = strings.Repeat(" ", gap/2)
		rightPad = strings.Repeat(" ", gap-gap/2)
	} else {
		leftPad = strings.Repeat(" ", gap)
	}

	content := lipgloss.JoinHorizontal(
		lipgloss.Left,
		title,
		leftPad,
		middle,
		rightPad,
		clock,
	)

	return styles.Header.Width(m.width).Render(content)
}

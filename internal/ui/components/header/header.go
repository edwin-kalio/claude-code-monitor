// Package header provides the header UI component
package header

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eduardolat/ccm/internal/ui/styles"
)

// ANSI art logo for CCM - Claude Code Monitor
// Compact 3-line design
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
	flashMsg  string    // Temporary flash message
	flashTime time.Time // When flash was set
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

// View renders the header
func (m Model) View() string {
	// Determine if we have enough width for full logo
	logoWidth := lipgloss.Width(logoLines[0])
	useFullLogo := m.width >= logoWidth+25 // Need space for clock and padding

	var content string

	if useFullLogo {
		content = m.renderFullLogo()
	} else {
		content = m.renderCompactHeader()
	}

	return content
}

// renderFullLogo renders the ANSI art logo with gradient colors
func (m Model) renderFullLogo() string {
	// Gradient colors from orange to coral (Claude-inspired)
	gradientColors := []lipgloss.Color{
		lipgloss.Color("#ff7b72"), // Coral
		lipgloss.Color("#ff8c66"), // Light coral
		lipgloss.Color("#ffa657"), // Orange
		lipgloss.Color("#ffb86c"), // Light orange
		lipgloss.Color("#ffc98a"), // Pale orange
		lipgloss.Color("#ffd9a8"), // Very light orange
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

	// Right side info (clock and subtitle)
	subtitle := lipgloss.NewStyle().
		Foreground(styles.Comment).
		Italic(true).
		Render("Claude Code Monitor")

	clock := styles.HeaderClock.Render(m.clock.Format("15:04:05"))

	// Flash message
	flash := ""
	if m.flashMsg != "" {
		flash = styles.HeaderFlash.Render(m.flashMsg)
	}

	// Build right side content
	rightContent := lipgloss.JoinVertical(
		lipgloss.Right,
		"",
		subtitle,
		clock,
		flash,
	)

	// Calculate spacing between logo and right content
	logoWidth := lipgloss.Width(logoLines[0])
	rightWidth := lipgloss.Width(subtitle)
	gap := m.width - logoWidth - rightWidth - 4
	if gap < 1 {
		gap = 1
	}

	// Join logo and right content
	content := lipgloss.JoinHorizontal(
		lipgloss.Top,
		logo,
		strings.Repeat(" ", gap),
		rightContent,
	)

	return styles.Header.Width(m.width).Render(content)
}

// renderCompactHeader renders a compact header for narrow terminals
func (m Model) renderCompactHeader() string {
	// Logo with gradient effect
	logoStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#ffa657")).
		Bold(true)

	title := logoStyle.Render(logoCompact)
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

// Package help provides the help overlay UI component
package help

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eduardolat/ccm/internal/ui/styles"
)

// keyBinding represents a single key binding
type keyBinding struct {
	key         string
	description string
}

// bindingGroup represents a group of related bindings
type bindingGroup struct {
	title    string
	bindings []keyBinding
}

// Model represents the help overlay component
type Model struct {
	visible bool
	width   int
	height  int
}

// New creates a new help model
func New() Model {
	return Model{}
}

// Init initializes the help overlay
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "?", "h", "esc", "q":
			if m.visible {
				m.visible = false
			}
		}
	}
	return m, nil
}

// Show shows the help overlay
func (m Model) Show() Model {
	m.visible = true
	return m
}

// Hide hides the help overlay
func (m Model) Hide() Model {
	m.visible = false
	return m
}

// Toggle toggles the help overlay visibility
func (m Model) Toggle() Model {
	m.visible = !m.visible
	return m
}

// Visible returns whether the help is visible
func (m Model) Visible() bool {
	return m.visible
}

// SetDimensions sets the overlay dimensions
func (m Model) SetDimensions(width, height int) Model {
	m.width = width
	m.height = height
	return m
}

// View renders the help overlay
func (m Model) View() string {
	if !m.visible {
		return ""
	}

	groups := []bindingGroup{
		{
			title: "Navigation",
			bindings: []keyBinding{
				{"↑/k", "Move up"},
				{"↓/j", "Move down"},
				{"Tab", "Switch focus"},
				{"Enter", "Select/Expand"},
				{"g/G", "Go to top/bottom"},
			},
		},
		{
			title: "Log Stream",
			bindings: []keyBinding{
				{"e", "Expand/collapse entry"},
				{"f", "Toggle follow mode"},
				{"/", "Search/filter"},
				{"Esc", "Clear filter"},
			},
		},
		{
			title: "View",
			bindings: []keyBinding{
				{"1", "Dashboard view"},
				{"2", "Single session view"},
				{"3", "Compact view"},
				{"t", "Toggle theme"},
			},
		},
		{
			title: "General",
			bindings: []keyBinding{
				{"?/h", "Show/hide help"},
				{"r", "Refresh sessions"},
				{"q", "Quit"},
				{"Ctrl+C", "Force quit"},
			},
		},
	}

	// Calculate column widths
	maxKeyWidth := 0
	maxDescWidth := 0
	for _, group := range groups {
		for _, b := range group.bindings {
			if len(b.key) > maxKeyWidth {
				maxKeyWidth = len(b.key)
			}
			if len(b.description) > maxDescWidth {
				maxDescWidth = len(b.description)
			}
		}
	}

	// Render groups
	var columns []string
	for _, group := range groups {
		var lines []string

		// Group title
		titleStyle := lipgloss.NewStyle().
			Foreground(styles.Cyan).
			Bold(true).
			Underline(true)
		lines = append(lines, titleStyle.Render(group.title))
		lines = append(lines, "")

		// Bindings
		keyStyle := lipgloss.NewStyle().
			Foreground(styles.Yellow).
			Width(maxKeyWidth + 2)
		descStyle := lipgloss.NewStyle().
			Foreground(styles.Foreground)

		for _, b := range group.bindings {
			line := keyStyle.Render(b.key) + descStyle.Render(b.description)
			lines = append(lines, line)
		}

		columns = append(columns, strings.Join(lines, "\n"))
	}

	// Join columns with spacing
	content := lipgloss.JoinHorizontal(
		lipgloss.Top,
		columns[0], "   ",
		columns[1], "   ",
		columns[2], "   ",
		columns[3],
	)

	// Title
	title := lipgloss.NewStyle().
		Foreground(styles.Cyan).
		Bold(true).
		Render("Claude Code Monitor - Help")

	footer := lipgloss.NewStyle().
		Foreground(styles.Comment).
		Italic(true).
		Render("Press ? or Esc to close")

	// Combine
	inner := lipgloss.JoinVertical(
		lipgloss.Center,
		title,
		"",
		content,
		"",
		footer,
	)

	// Center in available space
	boxWidth := lipgloss.Width(inner) + 4
	boxHeight := lipgloss.Height(inner) + 2

	box := styles.HelpBox.
		Width(boxWidth).
		Render(inner)

	// Center horizontally and vertically
	hPad := (m.width - boxWidth) / 2
	vPad := (m.height - boxHeight) / 2

	if hPad < 0 {
		hPad = 0
	}
	if vPad < 0 {
		vPad = 0
	}

	padded := lipgloss.NewStyle().
		PaddingLeft(hPad).
		PaddingTop(vPad).
		Render(box)

	return padded
}

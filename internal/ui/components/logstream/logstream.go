// Package logstream provides the activity log stream UI component
package logstream

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eduardolat/ccm/internal/domain"
	"github.com/eduardolat/ccm/internal/ui/styles"
)

// ExpandMsg is sent when an entry is expanded/collapsed
type ExpandMsg struct {
	Index    int
	Expanded bool
}

// Model represents the log stream component
type Model struct {
	viewport     viewport.Model
	activities   []domain.Activity
	expanded     map[int]bool // Track expanded entries
	selectedIdx  int
	width        int
	height       int
	focused      bool
	autoScroll   bool
	filter       string
}

// New creates a new log stream model
func New() Model {
	vp := viewport.New(0, 0)
	vp.Style = lipgloss.NewStyle()

	return Model{
		viewport:   vp,
		expanded:   make(map[int]bool),
		autoScroll: true,
	}
}

// Init initializes the log stream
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
			if m.selectedIdx > 0 {
				m.selectedIdx--
				m.autoScroll = false
			}
		case "down", "j":
			if m.selectedIdx < len(m.activities)-1 {
				m.selectedIdx++
			}
		case "enter", "e":
			// Toggle expansion
			m.expanded[m.selectedIdx] = !m.expanded[m.selectedIdx]
		case "g":
			// Go to top
			m.selectedIdx = 0
			m.autoScroll = false
		case "G":
			// Go to bottom
			if len(m.activities) > 0 {
				m.selectedIdx = len(m.activities) - 1
			}
			m.autoScroll = true
		case "f":
			// Toggle auto-scroll (follow mode)
			m.autoScroll = !m.autoScroll
			if m.autoScroll && len(m.activities) > 0 {
				m.selectedIdx = len(m.activities) - 1
			}
		}
		// Rebuild content after key press
		m = m.rebuildContent()
	}

	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

// SetActivities updates the activity list
func (m Model) SetActivities(activities []domain.Activity) Model {
	m.activities = activities

	// If auto-scroll is on, move selection to end
	if m.autoScroll && len(activities) > 0 {
		m.selectedIdx = len(activities) - 1
	}

	// Clamp selection
	if m.selectedIdx >= len(activities) {
		m.selectedIdx = len(activities) - 1
	}
	if m.selectedIdx < 0 {
		m.selectedIdx = 0
	}

	return m.rebuildContent()
}

// SetDimensions sets the component dimensions
func (m Model) SetDimensions(width, height int) Model {
	m.width = width
	m.height = height
	m.viewport.Width = width - 4   // Account for borders and padding
	m.viewport.Height = height - 4 // Account for title and borders
	return m.rebuildContent()
}

// SetFilter sets the filter text
func (m Model) SetFilter(filter string) Model {
	m.filter = strings.ToLower(filter)
	return m.rebuildContent()
}

// Focus sets focus on the log stream
func (m Model) Focus() Model {
	m.focused = true
	return m
}

// Blur removes focus from the log stream
func (m Model) Blur() Model {
	m.focused = false
	return m
}

// rebuildContent rebuilds the viewport content
func (m Model) rebuildContent() Model {
	if len(m.activities) == 0 {
		m.viewport.SetContent(styles.EmptyState.Render("No activities yet"))
		return m
	}

	var lines []string
	visibleIdx := 0

	for i, activity := range m.activities {
		// Apply filter
		if m.filter != "" && !activityMatchesFilter(activity, m.filter) {
			continue
		}

		isSelected := i == m.selectedIdx
		isExpanded := m.expanded[i]

		line := m.renderActivity(activity, isSelected, isExpanded, visibleIdx)
		lines = append(lines, line)

		visibleIdx++
	}

	content := strings.Join(lines, "\n")
	m.viewport.SetContent(content)

	// Scroll to selection if needed
	if m.autoScroll {
		m.viewport.GotoBottom()
	}

	return m
}

// renderActivity renders a single activity entry
func (m Model) renderActivity(a domain.Activity, selected, expanded bool, idx int) string {
	var sb strings.Builder

	// Timestamp
	timestamp := styles.Timestamp.Render(a.Timestamp.Format("15:04:05"))

	// Tool tag
	tag := m.getToolTag(a)

	// Summary
	summary := a.GenerateSummary()
	if len(summary) > m.width-30 {
		summary = summary[:m.width-33] + "..."
	}

	// Selection indicator
	selector := "  "
	if selected {
		selector = styles.Cursor.Render("▶ ")
	}

	// Main line
	mainLine := fmt.Sprintf("%s%s %s %s", selector, timestamp, tag, summary)
	sb.WriteString(mainLine)

	// Expanded details
	if expanded && selected {
		sb.WriteString("\n")
		details := m.renderDetails(a)
		sb.WriteString(details)
	}

	return sb.String()
}

// getToolTag returns the styled tag for an activity
func (m Model) getToolTag(a domain.Activity) string {
	name := a.ToolName
	if name == "" {
		switch a.Type {
		case domain.ActivityTypeMessage:
			return styles.ToolTagMessage.Render("MSG")
		case domain.ActivityTypeThinking:
			return styles.ToolTagThinking.Render("THINK")
		case domain.ActivityTypeUserPrompt:
			return styles.ToolTagUser.Render("USER")
		case domain.ActivityTypeError:
			return styles.ToolTagError.Render("ERR")
		default:
			return styles.ToolTagDefault.Render("???")
		}
	}

	// Categorize tool
	cat := domain.CategorizeTool(name)
	switch cat {
	case domain.ToolCategoryFile:
		return styles.ToolTagFile.Render(name)
	case domain.ToolCategorySearch:
		return styles.ToolTagSearch.Render(name)
	case domain.ToolCategoryCommand:
		return styles.ToolTagCommand.Render(name)
	case domain.ToolCategoryWeb:
		return styles.ToolTagWeb.Render(name)
	case domain.ToolCategoryAgent:
		return styles.ToolTagAgent.Render(name)
	default:
		return styles.ToolTagDefault.Render(name)
	}
}

// renderDetails renders expanded details for an activity
func (m Model) renderDetails(a domain.Activity) string {
	var lines []string

	// File path
	if a.Details.FilePath != "" {
		lines = append(lines, fmt.Sprintf("    File: %s", a.Details.FilePath))
	}

	// Line range
	if a.Details.LineStart > 0 {
		if a.Details.LineEnd > 0 && a.Details.LineEnd != a.Details.LineStart {
			lines = append(lines, fmt.Sprintf("    Lines: %d-%d", a.Details.LineStart, a.Details.LineEnd))
		} else {
			lines = append(lines, fmt.Sprintf("    Line: %d", a.Details.LineStart))
		}
	}

	// Command
	if a.Details.Command != "" {
		cmd := a.Details.Command
		if len(cmd) > 60 {
			cmd = cmd[:57] + "..."
		}
		lines = append(lines, fmt.Sprintf("    Cmd: %s", cmd))
	}

	// Pattern
	if a.Details.Pattern != "" {
		pattern := a.Details.Pattern
		if len(pattern) > 50 {
			pattern = pattern[:47] + "..."
		}
		lines = append(lines, fmt.Sprintf("    Pattern: %s", pattern))
	}

	// URL
	if a.Details.URL != "" {
		url := a.Details.URL
		if len(url) > 60 {
			url = url[:57] + "..."
		}
		lines = append(lines, fmt.Sprintf("    URL: %s", url))
	}

	// Diff preview
	if a.Details.DiffPreview != "" {
		lines = append(lines, "    Diff:")
		diffLines := strings.Split(a.Details.DiffPreview, "\n")
		for _, dl := range diffLines {
			if len(dl) > m.width-10 {
				dl = dl[:m.width-13] + "..."
			}
			if strings.HasPrefix(dl, "+") {
				lines = append(lines, "      "+styles.DiffAdded.Render(dl))
			} else if strings.HasPrefix(dl, "-") {
				lines = append(lines, "      "+styles.DiffRemoved.Render(dl))
			} else {
				lines = append(lines, "      "+dl)
			}
		}
	}

	// Full content preview
	if len(lines) == 0 && a.Content != "" {
		content := a.Content
		if len(content) > 200 {
			content = content[:197] + "..."
		}
		lines = append(lines, fmt.Sprintf("    Content: %s", content))
	}

	if len(lines) == 0 {
		lines = append(lines, "    (No additional details)")
	}

	return styles.DetailsBox.Width(m.width - 6).Render(strings.Join(lines, "\n"))
}

// View renders the log stream
func (m Model) View() string {
	// Title with scroll indicator
	title := styles.LogStreamTitle.Render("Activity Log")

	scrollIndicator := ""
	if !m.autoScroll {
		scrollIndicator = styles.ScrollIndicator.Render(" [PAUSED]")
	}

	header := lipgloss.JoinHorizontal(lipgloss.Left, title, scrollIndicator)

	// Content
	content := m.viewport.View()

	// Combine with border
	borderStyle := styles.NormalBorder
	if m.focused {
		borderStyle = styles.FocusedBorder
	}

	inner := lipgloss.JoinVertical(lipgloss.Left, header, content)
	return borderStyle.
		Width(m.width).
		Height(m.height).
		Render(inner)
}

// activityMatchesFilter checks if activity matches filter text
func activityMatchesFilter(a domain.Activity, filter string) bool {
	// Match content
	if strings.Contains(strings.ToLower(a.Content), filter) {
		return true
	}
	// Match tool name
	if strings.Contains(strings.ToLower(a.ToolName), filter) {
		return true
	}
	// Match file path
	if strings.Contains(strings.ToLower(a.Details.FilePath), filter) {
		return true
	}
	return false
}

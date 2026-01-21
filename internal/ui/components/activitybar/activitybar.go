// Package activitybar provides the activity summary bar UI component
package activitybar

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eduardolat/ccm/internal/domain"
	"github.com/eduardolat/ccm/internal/ui/styles"
)

// Model represents the activity bar component
type Model struct {
	width         int
	sessionCount  int
	activeCount   int
	totalTokens   domain.TokenUsage
	recentTools   []string
	lastActivity  string
}

// New creates a new activity bar model
func New() Model {
	return Model{}
}

// Init initializes the activity bar
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	// Activity bar is read-only, no updates needed
	return m, nil
}

// SetWidth sets the component width
func (m Model) SetWidth(w int) Model {
	m.width = w
	return m
}

// SetStats updates the statistics displayed
func (m Model) SetStats(sessions []domain.Session, activities []domain.Activity) Model {
	m.sessionCount = len(sessions)
	m.activeCount = 0
	m.totalTokens = domain.TokenUsage{}

	// Count active sessions and aggregate tokens
	for _, s := range sessions {
		if s.ActivityStatus() == domain.StatusActive {
			m.activeCount++
		}
		m.totalTokens.InputTokens += s.TokenUsage.InputTokens
		m.totalTokens.OutputTokens += s.TokenUsage.OutputTokens
		m.totalTokens.CacheReadTokens += s.TokenUsage.CacheReadTokens
		m.totalTokens.CacheWriteTokens += s.TokenUsage.CacheWriteTokens
	}

	// Get recent tools from activities
	toolCounts := make(map[string]int)
	for _, a := range activities {
		if a.ToolName != "" {
			toolCounts[a.ToolName]++
		}
	}

	// Get top 5 tools
	m.recentTools = topTools(toolCounts, 5)

	// Last activity timestamp
	if len(activities) > 0 {
		last := activities[len(activities)-1]
		m.lastActivity = last.Timestamp.Format("15:04:05")
	} else {
		m.lastActivity = "--:--:--"
	}

	return m
}

// topTools returns the top N tools by count
func topTools(counts map[string]int, n int) []string {
	if len(counts) == 0 {
		return nil
	}

	// Simple selection sort for top N
	type toolCount struct {
		name  string
		count int
	}

	var tools []toolCount
	for name, count := range counts {
		tools = append(tools, toolCount{name, count})
	}

	// Sort descending
	for i := 0; i < len(tools)-1; i++ {
		maxIdx := i
		for j := i + 1; j < len(tools); j++ {
			if tools[j].count > tools[maxIdx].count {
				maxIdx = j
			}
		}
		tools[i], tools[maxIdx] = tools[maxIdx], tools[i]
	}

	// Take top N
	result := make([]string, 0, n)
	for i := 0; i < len(tools) && i < n; i++ {
		result = append(result, tools[i].name)
	}

	return result
}

// View renders the activity bar
func (m Model) View() string {
	// Sessions stat
	sessionsLabel := styles.ActivityBarTitle.Render("Sessions:")
	sessionsValue := fmt.Sprintf("%d (%d active)", m.sessionCount, m.activeCount)

	// Tokens stat
	tokensLabel := styles.ActivityBarTitle.Render("Tokens:")
	tokensValue := fmt.Sprintf("In:%s Out:%s",
		m.totalTokens.FormattedInput(),
		m.totalTokens.FormattedOutput())

	// Recent tools
	toolsLabel := styles.ActivityBarTitle.Render("Tools:")
	toolsValue := "--"
	if len(m.recentTools) > 0 {
		toolsValue = strings.Join(m.recentTools, ", ")
	}

	// Last activity
	lastLabel := styles.ActivityBarTitle.Render("Last:")
	lastValue := m.lastActivity

	// Build the bar
	sep := styles.Separator.Render(" │ ")

	parts := []string{
		sessionsLabel + " " + sessionsValue,
		tokensLabel + " " + tokensValue,
		toolsLabel + " " + toolsValue,
		lastLabel + " " + lastValue,
	}

	content := strings.Join(parts, sep)

	return styles.ActivityBar.
		Width(m.width).
		Render(content)
}

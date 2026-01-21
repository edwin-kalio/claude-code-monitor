package app

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/eduardolat/ccm/internal/domain"
	"github.com/eduardolat/ccm/internal/ui/styles"
)

// View renders the application
func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Initializing..."
	}

	// Show help overlay if active
	if m.showHelp {
		return m.renderWithOverlay(m.helpOverlay.View())
	}

	// Build main layout
	var content string
	switch m.displayMode {
	case domain.DisplayModeDashboard:
		content = m.renderDashboard()
	case domain.DisplayModeSingle:
		content = m.renderSingle()
	case domain.DisplayModeCompact:
		content = m.renderCompact()
	}

	// Compose full view
	return lipgloss.JoinVertical(
		lipgloss.Left,
		m.header.View(),
		content,
		m.activityBar.View(),
		m.renderStatusLine(),
	)
}

// renderWithOverlay renders the main view with an overlay on top
func (m Model) renderWithOverlay(overlay string) string {
	// Center the overlay on the screen
	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		overlay,
		lipgloss.WithWhitespaceBackground(styles.Background),
	)
}

// renderDashboard renders the split-pane dashboard
func (m Model) renderDashboard() string {
	// Session list
	sessionList := m.sessionList.View()

	// Log stream
	logStream := m.logStream.View()

	// Join horizontally
	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		sessionList,
		logStream,
	)
}

// renderSingle renders full-screen log stream
func (m Model) renderSingle() string {
	return m.logStream.View()
}

// renderCompact renders minimal view (just session list in compact form)
func (m Model) renderCompact() string {
	// For compact mode, show condensed session info
	sessions := m.store.GetSessions()
	var lines []string

	for _, s := range sessions {
		status := "○"
		switch s.ActivityStatus() {
		case domain.StatusActive:
			status = styles.DiffAdded.Render("●")
		case domain.StatusStale:
			status = styles.Timestamp.Render("◌")
		}

		name := s.DisplayName
		if len(name) > 30 {
			name = name[:27] + "..."
		}

		line := lipgloss.JoinHorizontal(
			lipgloss.Left,
			status, " ",
			name, " ",
			styles.Timestamp.Render(s.TokenUsage.FormattedOutput()),
		)
		lines = append(lines, line)
	}

	if len(lines) == 0 {
		return styles.EmptyState.Width(m.width).Render("No sessions found")
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// renderStatusLine renders the bottom status/shortcut line
func (m Model) renderStatusLine() string {
	if m.showSearch {
		searchPrompt := lipgloss.JoinHorizontal(
			lipgloss.Left,
			styles.SessionListTitle.Render("Search: "),
			m.filterText,
			styles.Cursor.Render("█"),
		)
		return styles.SearchBar.Width(m.width).Render(searchPrompt)
	}

	// Error display
	if m.err != nil {
		return styles.ToolTagError.Width(m.width).Render("Error: " + m.err.Error())
	}

	// Loading state
	if m.loading {
		return styles.StatusLine.Width(m.width).Render("Loading sessions...")
	}

	// Normal shortcuts
	shortcuts := []string{
		"[Tab] Switch",
		"[Enter] Select",
		"[/] Search",
		"[1/2/3] View",
		"[?] Help",
		"[q] Quit",
	}

	shortcutStr := strings.Join(shortcuts, "  ")
	return styles.StatusLine.Width(m.width).Render(shortcutStr)
}

package store

import (
	"strings"

	"github.com/eduardolat/ccm/internal/domain"
)

// FilteredSessions returns sessions matching a filter
func FilteredSessions(sessions []domain.Session, filter string) []domain.Session {
	if filter == "" {
		return sessions
	}

	filter = strings.ToLower(filter)
	var result []domain.Session
	for _, s := range sessions {
		if matchesFilter(s, filter) {
			result = append(result, s)
		}
	}
	return result
}

// matchesFilter checks if a session matches the filter text
func matchesFilter(s domain.Session, filter string) bool {
	// Match display name
	if strings.Contains(strings.ToLower(s.DisplayName), filter) {
		return true
	}
	// Match branch
	if strings.Contains(strings.ToLower(s.Branch), filter) {
		return true
	}
	// Match project path
	if strings.Contains(strings.ToLower(s.ProjectPath), filter) {
		return true
	}
	return false
}

// FilteredActivities returns activities matching a filter
func FilteredActivities(activities []domain.Activity, filter string) []domain.Activity {
	if filter == "" {
		return activities
	}

	filter = strings.ToLower(filter)
	var result []domain.Activity
	for _, a := range activities {
		if activityMatchesFilter(a, filter) {
			result = append(result, a)
		}
	}
	return result
}

// activityMatchesFilter checks if an activity matches the filter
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

// SessionsByStatus groups sessions by activity status
func SessionsByStatus(sessions []domain.Session) map[domain.ActivityStatus][]domain.Session {
	result := make(map[domain.ActivityStatus][]domain.Session)
	for _, s := range sessions {
		status := s.ActivityStatus()
		result[status] = append(result[status], s)
	}
	return result
}

package store

import (
	"testing"
	"time"

	"github.com/eduardolat/ccm/internal/domain"
)

func TestFilteredSessions(t *testing.T) {
	sessions := []domain.Session{
		{ID: "1", DisplayName: "kalio/platform", Branch: "main", ProjectPath: "/Users/test/Projects/kalio"},
		{ID: "2", DisplayName: "myapp/api", Branch: "feature-auth", ProjectPath: "/Users/test/Projects/myapp"},
		{ID: "3", DisplayName: "testing/lib", Branch: "develop", ProjectPath: "/home/user/testing"},
	}

	tests := []struct {
		name     string
		filter   string
		expected int
		contains string
	}{
		{
			name:     "empty filter returns all",
			filter:   "",
			expected: 3,
		},
		{
			name:     "filter by display name",
			filter:   "kalio",
			expected: 1,
			contains: "1",
		},
		{
			name:     "filter by branch",
			filter:   "feature",
			expected: 1,
			contains: "2",
		},
		{
			name:     "filter by path",
			filter:   "Projects",
			expected: 2, // kalio and myapp
		},
		{
			name:     "case insensitive",
			filter:   "KALIO",
			expected: 1,
			contains: "1",
		},
		{
			name:     "no matches",
			filter:   "nonexistent",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FilteredSessions(sessions, tt.filter)
			if len(result) != tt.expected {
				t.Errorf("FilteredSessions() returned %d results, want %d", len(result), tt.expected)
			}
			if tt.contains != "" && len(result) > 0 {
				found := false
				for _, s := range result {
					if s.ID == tt.contains {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("FilteredSessions() should contain session %s", tt.contains)
				}
			}
		})
	}
}

func TestFilteredActivities(t *testing.T) {
	activities := []domain.Activity{
		{ID: "1", Content: "Reading config file", ToolName: "Read", Details: domain.ActivityDetails{FilePath: "/app/config.yaml"}},
		{ID: "2", Content: "Editing main.go", ToolName: "Edit", Details: domain.ActivityDetails{FilePath: "/app/main.go"}},
		{ID: "3", Content: "Running tests", ToolName: "Bash", Details: domain.ActivityDetails{Command: "go test ./..."}},
		{ID: "4", Content: "Searching patterns", ToolName: "Grep", Details: domain.ActivityDetails{Pattern: "func.*Error"}},
	}

	tests := []struct {
		name     string
		filter   string
		expected int
	}{
		{
			name:     "empty filter returns all",
			filter:   "",
			expected: 4,
		},
		{
			name:     "filter by content",
			filter:   "config",
			expected: 1,
		},
		{
			name:     "filter by tool name",
			filter:   "bash",
			expected: 1,
		},
		{
			name:     "filter by file path",
			filter:   "main.go",
			expected: 1,
		},
		{
			name:     "case insensitive",
			filter:   "EDIT",
			expected: 1,
		},
		{
			name:     "no matches",
			filter:   "nonexistent",
			expected: 0,
		},
		{
			name:     "partial match in content",
			filter:   "test",
			expected: 1, // "Running tests"
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FilteredActivities(activities, tt.filter)
			if len(result) != tt.expected {
				t.Errorf("FilteredActivities(%q) returned %d results, want %d", tt.filter, len(result), tt.expected)
			}
		})
	}
}

func TestSessionsByStatus(t *testing.T) {
	now := time.Now()
	sessions := []domain.Session{
		{ID: "active1", LastActivity: now},
		{ID: "active2", LastActivity: now.Add(-30 * time.Second)},
		{ID: "idle1", LastActivity: now.Add(-2 * time.Minute)},
		{ID: "idle2", LastActivity: now.Add(-4 * time.Minute)},
		{ID: "stale1", LastActivity: now.Add(-10 * time.Minute)},
		{ID: "stale2", LastActivity: now.Add(-1 * time.Hour)},
	}

	result := SessionsByStatus(sessions)

	if len(result[domain.StatusActive]) != 2 {
		t.Errorf("Active sessions = %d, want 2", len(result[domain.StatusActive]))
	}
	if len(result[domain.StatusIdle]) != 2 {
		t.Errorf("Idle sessions = %d, want 2", len(result[domain.StatusIdle]))
	}
	if len(result[domain.StatusStale]) != 2 {
		t.Errorf("Stale sessions = %d, want 2", len(result[domain.StatusStale]))
	}

	// Verify correct sessions in each category
	activeIDs := make(map[string]bool)
	for _, s := range result[domain.StatusActive] {
		activeIDs[s.ID] = true
	}
	if !activeIDs["active1"] || !activeIDs["active2"] {
		t.Error("Active category missing expected sessions")
	}
}

func TestMatchesFilter(t *testing.T) {
	session := domain.Session{
		DisplayName: "MyProject/App",
		Branch:      "feature-branch",
		ProjectPath: "/Users/dev/Projects/MyProject",
	}

	// Note: matchesFilter expects filter to already be lowercased
	// (as it's called from FilteredSessions which lowercases the filter)
	tests := []struct {
		filter   string
		expected bool
	}{
		{"myproject", true},  // display name
		{"feature", true},    // branch
		{"dev", true},        // path
		{"nonexistent", false},
		{"app", true},        // partial display name
		{"branch", true},     // branch (lowercase as expected by function)
		{"users", true},      // path
	}

	for _, tt := range tests {
		t.Run(tt.filter, func(t *testing.T) {
			result := matchesFilter(session, tt.filter)
			if result != tt.expected {
				t.Errorf("matchesFilter(%q) = %v, want %v", tt.filter, result, tt.expected)
			}
		})
	}
}

func TestActivityMatchesFilter(t *testing.T) {
	activity := domain.Activity{
		Content:  "Editing configuration",
		ToolName: "Edit",
		Details: domain.ActivityDetails{
			FilePath: "/app/config.yaml",
		},
	}

	// Note: activityMatchesFilter expects filter to already be lowercased
	// (as it's called from FilteredActivities which lowercases the filter)
	tests := []struct {
		filter   string
		expected bool
	}{
		{"edit", true},          // tool name
		{"config", true},        // content and file path
		{"yaml", true},          // file path
		{"nonexistent", false},
		{"editing", true},       // content (lowercase as expected by function)
		{"app", true},           // path
	}

	for _, tt := range tests {
		t.Run(tt.filter, func(t *testing.T) {
			result := activityMatchesFilter(activity, tt.filter)
			if result != tt.expected {
				t.Errorf("activityMatchesFilter(%q) = %v, want %v", tt.filter, result, tt.expected)
			}
		})
	}
}

func TestFilteredSessions_Empty(t *testing.T) {
	var sessions []domain.Session
	result := FilteredSessions(sessions, "test")
	if result != nil && len(result) != 0 {
		t.Errorf("FilteredSessions on empty slice should return empty, got %d", len(result))
	}
}

func TestFilteredActivities_Empty(t *testing.T) {
	var activities []domain.Activity
	result := FilteredActivities(activities, "test")
	if result != nil && len(result) != 0 {
		t.Errorf("FilteredActivities on empty slice should return empty, got %d", len(result))
	}
}

func TestSessionsByStatus_Empty(t *testing.T) {
	var sessions []domain.Session
	result := SessionsByStatus(sessions)
	if result == nil {
		t.Error("SessionsByStatus should return non-nil map")
	}
	// All status counts should be 0
	if len(result[domain.StatusActive]) != 0 {
		t.Error("Active count should be 0 for empty input")
	}
}

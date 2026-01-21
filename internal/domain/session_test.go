package domain

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSession_ActivityStatus(t *testing.T) {
	tests := []struct {
		name           string
		lastActivity   time.Time
		expectedStatus ActivityStatus
	}{
		{
			name:           "active - just now",
			lastActivity:   time.Now(),
			expectedStatus: StatusActive,
		},
		{
			name:           "active - 30 seconds ago",
			lastActivity:   time.Now().Add(-30 * time.Second),
			expectedStatus: StatusActive,
		},
		{
			name:           "idle - 2 minutes ago",
			lastActivity:   time.Now().Add(-2 * time.Minute),
			expectedStatus: StatusIdle,
		},
		{
			name:           "idle - 4 minutes ago",
			lastActivity:   time.Now().Add(-4 * time.Minute),
			expectedStatus: StatusIdle,
		},
		{
			name:           "stale - 10 minutes ago",
			lastActivity:   time.Now().Add(-10 * time.Minute),
			expectedStatus: StatusStale,
		},
		{
			name:           "stale - 1 hour ago",
			lastActivity:   time.Now().Add(-1 * time.Hour),
			expectedStatus: StatusStale,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Session{LastActivity: tt.lastActivity}
			got := s.ActivityStatus()
			if got != tt.expectedStatus {
				t.Errorf("ActivityStatus() = %v, want %v", got, tt.expectedStatus)
			}
		})
	}
}

func TestSession_IsActive(t *testing.T) {
	tests := []struct {
		name         string
		lastActivity time.Time
		expected     bool
	}{
		{
			name:         "is active - just now",
			lastActivity: time.Now(),
			expected:     true,
		},
		{
			name:         "not active - 5 minutes ago",
			lastActivity: time.Now().Add(-5 * time.Minute),
			expected:     false,
		},
		{
			name:         "not active - 1 hour ago",
			lastActivity: time.Now().Add(-1 * time.Hour),
			expected:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Session{LastActivity: tt.lastActivity}
			got := s.IsActive()
			if got != tt.expected {
				t.Errorf("IsActive() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestSession_TimeSinceActivity(t *testing.T) {
	tests := []struct {
		name         string
		lastActivity time.Time
		expected     string
	}{
		{
			name:         "just now",
			lastActivity: time.Now(),
			expected:     "just now",
		},
		{
			name:         "30 seconds ago",
			lastActivity: time.Now().Add(-30 * time.Second),
			expected:     "just now",
		},
		{
			name:         "5 minutes ago",
			lastActivity: time.Now().Add(-5 * time.Minute),
			expected:     "5m ago",
		},
		{
			name:         "2 hours ago",
			lastActivity: time.Now().Add(-2 * time.Hour),
			expected:     "2h ago",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Session{LastActivity: tt.lastActivity}
			got := s.TimeSinceActivity()
			if got != tt.expected {
				t.Errorf("TimeSinceActivity() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestSession_TopTools(t *testing.T) {
	tests := []struct {
		name       string
		toolCounts map[string]int
		n          int
		wantLen    int
		wantFirst  string
	}{
		{
			name: "top 3 of 5 tools",
			toolCounts: map[string]int{
				"Read":  10,
				"Write": 5,
				"Edit":  15,
				"Bash":  3,
				"Grep":  8,
			},
			n:         3,
			wantLen:   3,
			wantFirst: "Edit", // 15 is highest
		},
		{
			name: "request more than available",
			toolCounts: map[string]int{
				"Read":  5,
				"Write": 3,
			},
			n:         5,
			wantLen:   2,
			wantFirst: "Read",
		},
		{
			name:       "empty tool counts",
			toolCounts: map[string]int{},
			n:          3,
			wantLen:    0,
		},
		{
			name:       "nil tool counts",
			toolCounts: nil,
			n:          3,
			wantLen:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Session{ToolCounts: tt.toolCounts}
			got := s.TopTools(tt.n)

			if len(got) != tt.wantLen {
				t.Errorf("TopTools() returned %d tools, want %d", len(got), tt.wantLen)
			}

			if tt.wantFirst != "" && len(got) > 0 {
				if got[0].Tool != tt.wantFirst {
					t.Errorf("TopTools() first tool = %v, want %v", got[0].Tool, tt.wantFirst)
				}
			}
		})
	}
}

func TestToolCount_String(t *testing.T) {
	tc := ToolCount{Tool: "Edit", Count: 5}
	expected := "Edit(5)"
	got := tc.String()
	if got != expected {
		t.Errorf("ToolCount.String() = %v, want %v", got, expected)
	}
}

func TestNewSession(t *testing.T) {
	// Create a temp directory for testing
	tmpDir := t.TempDir()
	projectDir := filepath.Join(tmpDir, "-Users-Test-Projects-myapp")
	err := os.MkdirAll(projectDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	jsonlPath := filepath.Join(projectDir, "abc123-def456.jsonl")
	// Create an empty file
	f, err := os.Create(jsonlPath)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	f.Close()

	session, err := NewSession(jsonlPath)
	if err != nil {
		t.Fatalf("NewSession() error = %v", err)
	}

	if session.ID != "abc123-def456" {
		t.Errorf("NewSession() ID = %v, want abc123-def456", session.ID)
	}

	if session.EncodedPath != "-Users-Test-Projects-myapp" {
		t.Errorf("NewSession() EncodedPath = %v, want -Users-Test-Projects-myapp", session.EncodedPath)
	}

	if session.ProjectPath != "/Users/Test/Projects/myapp" {
		t.Errorf("NewSession() ProjectPath = %v, want /Users/Test/Projects/myapp", session.ProjectPath)
	}

	if session.JSONLPath != jsonlPath {
		t.Errorf("NewSession() JSONLPath = %v, want %v", session.JSONLPath, jsonlPath)
	}

	if session.ToolCounts == nil {
		t.Error("NewSession() ToolCounts should not be nil")
	}
}

func TestDecodePath(t *testing.T) {
	tests := []struct {
		name     string
		encoded  string
		expected string
	}{
		{
			name:     "typical path",
			encoded:  "-Users-Edwin-Projects-kalio",
			expected: "/Users/Edwin/Projects/kalio",
		},
		{
			name:     "nested path",
			encoded:  "-Users-Edwin-Projects-kalio-platform",
			expected: "/Users/Edwin/Projects/kalio/platform",
		},
		{
			name:     "path without leading dash",
			encoded:  "some-other-format",
			expected: "some-other-format",
		},
		{
			name:     "root only",
			encoded:  "-home",
			expected: "/home",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DecodePath(tt.encoded)
			if got != tt.expected {
				t.Errorf("DecodePath(%q) = %q, want %q", tt.encoded, got, tt.expected)
			}
		})
	}
}

func TestGenerateDisplayName(t *testing.T) {
	tests := []struct {
		name        string
		projectPath string
		expected    string
	}{
		{
			name:        "typical path with Projects",
			projectPath: "/Users/Edwin/Projects/kalio",
			expected:    "kalio",
		},
		{
			name:        "nested path with Projects",
			projectPath: "/Users/Edwin/Projects/kalio/platform",
			expected:    "kalio/platform",
		},
		{
			name:        "deeply nested path with Projects",
			projectPath: "/Users/Edwin/Projects/kalio/platform/api",
			expected:    "kalio/platform",
		},
		{
			name:        "path without Projects marker",
			projectPath: "/home/user/code/myapp",
			expected:    "code/myapp",
		},
		{
			name:        "short path",
			projectPath: "/myapp",
			expected:    "/myapp",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GenerateDisplayName(tt.projectPath)
			if got != tt.expected {
				t.Errorf("GenerateDisplayName(%q) = %q, want %q", tt.projectPath, got, tt.expected)
			}
		})
	}
}

func TestActivityStatus_String(t *testing.T) {
	tests := []struct {
		status   ActivityStatus
		expected string
	}{
		{StatusActive, "active"},
		{StatusIdle, "idle"},
		{StatusStale, "stale"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			got := tt.status.String()
			if got != tt.expected {
				t.Errorf("ActivityStatus.String() = %v, want %v", got, tt.expected)
			}
		})
	}
}

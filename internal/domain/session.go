package domain

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Session represents a Claude Code session being monitored
type Session struct {
	ID           string         // UUID from filename
	ProjectPath  string         // Original path: /Users/Edwin/Projects/kalio
	EncodedPath  string         // Encoded: -Users-Edwin-Projects-kalio
	DisplayName  string         // Short: kalio/platform
	Branch       string         // Git branch (may be empty)
	JSONLPath    string         // Full path to .jsonl file
	LastActivity time.Time      // Last activity timestamp
	CreatedAt    time.Time      // Session start time
	TokenUsage   TokenUsage     // Cumulative tokens
	ToolCounts   map[string]int // Tool usage counts
	FilePosition int64          // Last read position in file
}

// ActivityStatus returns the current status based on time since last activity
func (s *Session) ActivityStatus() ActivityStatus {
	elapsed := time.Since(s.LastActivity)
	switch {
	case elapsed < 1*time.Minute:
		return StatusActive
	case elapsed < 5*time.Minute:
		return StatusIdle
	default:
		return StatusStale
	}
}

// IsActive returns true if session has recent activity
func (s *Session) IsActive() bool {
	return s.ActivityStatus() == StatusActive
}

// TimeSinceActivity returns human-readable time since last activity
func (s *Session) TimeSinceActivity() string {
	elapsed := time.Since(s.LastActivity)
	switch {
	case elapsed < time.Minute:
		return "just now"
	case elapsed < time.Hour:
		mins := int(elapsed.Minutes())
		return fmt.Sprintf("%dm ago", mins)
	default:
		hours := int(elapsed.Hours())
		return fmt.Sprintf("%dh ago", hours)
	}
}

// TopTools returns the top N tools by usage count
func (s *Session) TopTools(n int) []ToolCount {
	// Sort and return top N
	counts := make([]ToolCount, 0, len(s.ToolCounts))
	for tool, count := range s.ToolCounts {
		counts = append(counts, ToolCount{Tool: tool, Count: count})
	}
	sort.Slice(counts, func(i, j int) bool {
		return counts[i].Count > counts[j].Count
	})
	if len(counts) > n {
		counts = counts[:n]
	}
	return counts
}

// ToolCount represents a tool and its usage count
type ToolCount struct {
	Tool  string
	Count int
}

// String returns formatted tool count: "Edit(5)"
func (tc ToolCount) String() string {
	return fmt.Sprintf("%s(%d)", tc.Tool, tc.Count)
}

// NewSession creates a Session from a discovered JSONL file
func NewSession(jsonlPath string) (*Session, error) {
	// Extract session ID from filename
	id := strings.TrimSuffix(filepath.Base(jsonlPath), ".jsonl")

	// Extract encoded path from directory
	encodedPath := filepath.Base(filepath.Dir(jsonlPath))

	// Decode project path
	projectPath := DecodePath(encodedPath)

	// Generate display name
	displayName := GenerateDisplayName(projectPath)

	return &Session{
		ID:           id,
		ProjectPath:  projectPath,
		EncodedPath:  encodedPath,
		DisplayName:  displayName,
		JSONLPath:    jsonlPath,
		CreatedAt:    time.Now(),
		LastActivity: time.Now(),
		TokenUsage:   TokenUsage{},
		ToolCounts:   make(map[string]int),
	}, nil
}

// DecodePath converts Claude's encoded path back to filesystem path
// -Users-Edwin-Projects-kalio -> /Users/Edwin/Projects/kalio
func DecodePath(encoded string) string {
	if !strings.HasPrefix(encoded, "-") {
		return encoded
	}
	return "/" + strings.ReplaceAll(encoded[1:], "-", "/")
}

// GenerateDisplayName creates a short display name from a project path
// /Users/Edwin/Projects/kalio/platform -> kalio/platform
func GenerateDisplayName(projectPath string) string {
	parts := strings.Split(projectPath, "/")

	// Find "Projects" marker and take subsequent parts
	for i, part := range parts {
		if part == "Projects" && i+1 < len(parts) {
			remaining := parts[i+1:]
			if len(remaining) > 2 {
				remaining = remaining[:2]
			}
			return strings.Join(remaining, "/")
		}
	}

	// Fallback: last two parts
	if len(parts) >= 2 {
		return strings.Join(parts[len(parts)-2:], "/")
	}
	return filepath.Base(projectPath)
}

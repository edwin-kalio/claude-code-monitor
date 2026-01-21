package domain

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// Activity represents a single activity event in a session
type Activity struct {
	ID         string          // Unique identifier (tool_use_id or generated)
	SessionID  string          // Parent session ID
	Timestamp  time.Time       // When activity occurred
	Type       ActivityType    // Type of activity
	Role       Role            // user or assistant
	ToolName   string          // Tool name (for tool activities)
	Content    string          // Summary text for display
	Details    ActivityDetails // Full details for expansion
	IsExpanded bool            // UI expansion state
}

// ActivityType categorizes activities
type ActivityType int

const (
	ActivityTypeMessage ActivityType = iota
	ActivityTypeToolUse
	ActivityTypeToolResult
	ActivityTypeThinking
	ActivityTypeUserPrompt
	ActivityTypeError
)

// String returns the display name
func (at ActivityType) String() string {
	switch at {
	case ActivityTypeMessage:
		return "Message"
	case ActivityTypeToolUse:
		return "Tool"
	case ActivityTypeToolResult:
		return "Result"
	case ActivityTypeThinking:
		return "Thinking"
	case ActivityTypeUserPrompt:
		return "User"
	case ActivityTypeError:
		return "Error"
	default:
		return "Unknown"
	}
}

// Role represents the message author
type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// ActivityDetails holds tool-specific information
type ActivityDetails struct {
	// Common
	Raw map[string]any // Original JSON for debugging

	// Edit/Write specific
	FilePath    string
	OldString   string
	NewString   string
	LineStart   int
	LineEnd     int
	DiffPreview string // Formatted diff preview

	// Bash specific
	Command     string
	Description string
	Output      string
	ExitCode    int

	// Read/Glob/Grep specific
	Pattern string

	// Task specific
	TaskDescription string
	SubagentType    string

	// Web specific
	URL   string
	Query string

	// Error specific
	IsError      bool
	ErrorMessage string
}

// FormattedTime returns timestamp as HH:MM:SS
func (a *Activity) FormattedTime() string {
	return a.Timestamp.Format("15:04:05")
}

// CanExpand returns true if activity has expandable details
func (a *Activity) CanExpand() bool {
	switch a.Type {
	case ActivityTypeToolUse, ActivityTypeToolResult:
		return true
	case ActivityTypeThinking:
		return true
	default:
		return false
	}
}

// GenerateSummary creates a display summary for this activity
func (a Activity) GenerateSummary() string {
	if a.ToolName == "" {
		// For non-tool activities, use content preview
		content := a.Content
		if len(content) > 60 {
			content = content[:57] + "..."
		}
		return content
	}
	return GenerateToolSummary(a.ToolName, a.Details)
}

// GenerateToolSummary creates a display summary based on tool type
func GenerateToolSummary(toolName string, details ActivityDetails) string {
	switch toolName {
	case "Edit":
		return fmt.Sprintf("Editing %s", filepath.Base(details.FilePath))
	case "Write":
		return fmt.Sprintf("Writing %s", filepath.Base(details.FilePath))
	case "Read":
		return fmt.Sprintf("Reading %s", filepath.Base(details.FilePath))
	case "Bash":
		cmd := details.Command
		if len(cmd) > 50 {
			cmd = cmd[:47] + "..."
		}
		return fmt.Sprintf("$ %s", cmd)
	case "Glob":
		return fmt.Sprintf("Glob: %s", details.Pattern)
	case "Grep":
		return fmt.Sprintf("Grep: %s", details.Pattern)
	case "Task":
		return fmt.Sprintf("Task: %s", details.TaskDescription)
	case "WebFetch":
		return fmt.Sprintf("Fetch: %s", extractDomain(details.URL))
	case "WebSearch":
		return fmt.Sprintf("Search: %s", details.Query)
	case "TodoWrite":
		return "Updating todo list"
	default:
		return fmt.Sprintf("Using %s", toolName)
	}
}

// extractDomain extracts domain from URL
func extractDomain(url string) string {
	// Simple extraction - remove protocol and path
	url = strings.TrimPrefix(url, "https://")
	url = strings.TrimPrefix(url, "http://")
	if idx := strings.Index(url, "/"); idx > 0 {
		url = url[:idx]
	}
	if len(url) > 30 {
		return url[:27] + "..."
	}
	return url
}

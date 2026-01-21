# Domain Models

## Package Structure

```
internal/domain/
├── session.go      # Session aggregate
├── activity.go     # Activity entity
├── token.go        # Token value object
├── types.go        # Enums, type aliases
└── errors.go       # Domain errors
```

---

## Session

The Session is the primary aggregate representing a Claude Code session.

### Definition

```go
// internal/domain/session.go

package domain

import (
    "path/filepath"
    "strings"
    "time"
)

// Session represents a Claude Code session being monitored
type Session struct {
    ID           string            // UUID from filename
    ProjectPath  string            // Original path: /Users/Edwin/Projects/kalio
    EncodedPath  string            // Encoded: -Users-Edwin-Projects-kalio
    DisplayName  string            // Short: kalio/platform
    Branch       string            // Git branch (may be empty)
    JSONLPath    string            // Full path to .jsonl file
    LastActivity time.Time         // Last activity timestamp
    CreatedAt    time.Time         // Session start time
    TokenUsage   TokenUsage        // Cumulative tokens
    ToolCounts   map[string]int    // Tool usage counts
    FilePosition int64             // Last read position in file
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
```

### Session Builder

```go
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
```

---

## Activity

Activity represents a single event in a session (tool use, message, etc.).

### Definition

```go
// internal/domain/activity.go

package domain

import "time"

// Activity represents a single activity event in a session
type Activity struct {
    ID         string            // Unique identifier (tool_use_id or generated)
    SessionID  string            // Parent session ID
    Timestamp  time.Time         // When activity occurred
    Type       ActivityType      // Type of activity
    Role       Role              // user or assistant
    ToolName   string            // Tool name (for tool activities)
    Content    string            // Summary text for display
    Details    ActivityDetails   // Full details for expansion
    IsExpanded bool              // UI expansion state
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
    FilePath  string
    OldString string
    NewString string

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
```

### Activity Summary Generation

```go
// GenerateSummary creates a display summary based on tool type
func GenerateSummary(toolName string, details ActivityDetails) string {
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
```

---

## TokenUsage

Value object for tracking token consumption.

### Definition

```go
// internal/domain/token.go

package domain

import "fmt"

// TokenUsage tracks token consumption for a session
type TokenUsage struct {
    InputTokens      int64 // Total input tokens
    OutputTokens     int64 // Total output tokens
    CacheReadTokens  int64 // Tokens read from cache
    CacheWriteTokens int64 // Tokens written to cache
}

// Add accumulates token usage from another instance
func (t *TokenUsage) Add(other TokenUsage) {
    t.InputTokens += other.InputTokens
    t.OutputTokens += other.OutputTokens
    t.CacheReadTokens += other.CacheReadTokens
    t.CacheWriteTokens += other.CacheWriteTokens
}

// Total returns combined input + output tokens
func (t TokenUsage) Total() int64 {
    return t.InputTokens + t.OutputTokens
}

// FormattedInput returns human-readable input tokens (e.g., "12.4k")
func (t TokenUsage) FormattedInput() string {
    return formatTokenCount(t.InputTokens)
}

// FormattedOutput returns human-readable output tokens
func (t TokenUsage) FormattedOutput() string {
    return formatTokenCount(t.OutputTokens)
}

// CacheHitRate returns percentage of cache hits (0.0 - 1.0)
func (t TokenUsage) CacheHitRate() float64 {
    total := t.CacheReadTokens + t.CacheWriteTokens
    if total == 0 {
        return 0
    }
    return float64(t.CacheReadTokens) / float64(total)
}

// formatTokenCount formats token count for display
func formatTokenCount(count int64) string {
    switch {
    case count >= 1_000_000:
        return fmt.Sprintf("%.1fM", float64(count)/1_000_000)
    case count >= 1_000:
        return fmt.Sprintf("%.1fk", float64(count)/1_000)
    default:
        return fmt.Sprintf("%d", count)
    }
}
```

---

## Types and Constants

### Definition

```go
// internal/domain/types.go

package domain

// ActivityStatus indicates session activity level
type ActivityStatus int

const (
    StatusActive ActivityStatus = iota // < 1 minute
    StatusIdle                         // 1-5 minutes
    StatusStale                        // > 5 minutes
)

func (s ActivityStatus) String() string {
    switch s {
    case StatusActive:
        return "active"
    case StatusIdle:
        return "idle"
    case StatusStale:
        return "stale"
    default:
        return "unknown"
    }
}

// DisplayMode controls UI layout
type DisplayMode int

const (
    DisplayModeDashboard DisplayMode = iota // Split view
    DisplayModeSingle                       // Full log stream
    DisplayModeCompact                      // Minimal view
)

// KnownTools lists all recognized Claude Code tools
var KnownTools = []string{
    "Edit", "Write", "Read", "Glob", "Grep",
    "Bash", "Task", "WebFetch", "WebSearch",
    "TodoWrite", "AskUserQuestion", "EnterPlanMode",
    "ExitPlanMode", "NotebookEdit", "Skill", "KillShell",
}

// ToolCategory groups tools by type
type ToolCategory int

const (
    ToolCategoryFile    ToolCategory = iota // Edit, Write, Read
    ToolCategorySearch                       // Glob, Grep
    ToolCategoryCommand                      // Bash, KillShell
    ToolCategoryWeb                          // WebFetch, WebSearch
    ToolCategoryAgent                        // Task
    ToolCategoryOther                        // TodoWrite, etc.
)

// GetToolCategory returns the category for a tool
func GetToolCategory(tool string) ToolCategory {
    switch tool {
    case "Edit", "Write", "Read", "NotebookEdit":
        return ToolCategoryFile
    case "Glob", "Grep":
        return ToolCategorySearch
    case "Bash", "KillShell":
        return ToolCategoryCommand
    case "WebFetch", "WebSearch":
        return ToolCategoryWeb
    case "Task":
        return ToolCategoryAgent
    default:
        return ToolCategoryOther
    }
}
```

---

## Domain Errors

```go
// internal/domain/errors.go

package domain

import "errors"

var (
    // ErrSessionNotFound indicates session doesn't exist
    ErrSessionNotFound = errors.New("session not found")

    // ErrInvalidJSONL indicates malformed JSONL data
    ErrInvalidJSONL = errors.New("invalid JSONL format")

    // ErrParseContent indicates content parsing failure
    ErrParseContent = errors.New("failed to parse content")

    // ErrFileNotAccessible indicates file permission/access issues
    ErrFileNotAccessible = errors.New("file not accessible")
)
```

---

## Path Utilities

```go
// pkg/claude/paths.go

package claude

import (
    "os"
    "path/filepath"
    "strings"
)

// DefaultProjectsDir returns the Claude projects directory
func DefaultProjectsDir() string {
    home, _ := os.UserHomeDir()
    return filepath.Join(home, ".claude", "projects")
}

// EncodePath converts a filesystem path to Claude's encoded format
// /Users/Edwin/Projects/kalio -> -Users-Edwin-Projects-kalio
func EncodePath(path string) string {
    return strings.ReplaceAll(path, "/", "-")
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
```

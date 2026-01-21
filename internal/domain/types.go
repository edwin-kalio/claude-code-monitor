// Package domain contains the core business logic and models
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
	ToolCategorySearch                      // Glob, Grep
	ToolCategoryCommand                     // Bash, KillShell
	ToolCategoryWeb                         // WebFetch, WebSearch
	ToolCategoryAgent                       // Task
	ToolCategoryOther                       // TodoWrite, etc.
)

// CategorizeTool returns the category for a tool (alias for GetToolCategory)
func CategorizeTool(tool string) ToolCategory {
	return GetToolCategory(tool)
}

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

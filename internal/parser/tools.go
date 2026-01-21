package parser

import (
	"github.com/eduardolat/ccm/internal/domain"
)

// extractToolDetails parses tool-specific input fields
func extractToolDetails(toolName string, input map[string]any) domain.ActivityDetails {
	details := domain.ActivityDetails{Raw: input}

	switch toolName {
	case "Edit", "Write":
		if path, ok := input["file_path"].(string); ok {
			details.FilePath = path
		}
		if old, ok := input["old_string"].(string); ok {
			details.OldString = old
		}
		if newStr, ok := input["new_string"].(string); ok {
			details.NewString = newStr
		}
		if content, ok := input["content"].(string); ok {
			details.NewString = content
		}

	case "Read":
		if path, ok := input["file_path"].(string); ok {
			details.FilePath = path
		}

	case "Bash":
		if cmd, ok := input["command"].(string); ok {
			details.Command = cmd
		}
		if desc, ok := input["description"].(string); ok {
			details.Description = desc
		}

	case "Glob":
		if pattern, ok := input["pattern"].(string); ok {
			details.Pattern = pattern
		}

	case "Grep":
		if pattern, ok := input["pattern"].(string); ok {
			details.Pattern = pattern
		}

	case "Task":
		if desc, ok := input["description"].(string); ok {
			details.TaskDescription = desc
		}
		if subagent, ok := input["subagent_type"].(string); ok {
			details.SubagentType = subagent
		}
		if prompt, ok := input["prompt"].(string); ok {
			if details.TaskDescription == "" {
				// Use prompt if description is empty
				if len(prompt) > 50 {
					details.TaskDescription = prompt[:47] + "..."
				} else {
					details.TaskDescription = prompt
				}
			}
		}

	case "WebFetch":
		if url, ok := input["url"].(string); ok {
			details.URL = url
		}

	case "WebSearch":
		if query, ok := input["query"].(string); ok {
			details.Query = query
		}

	case "NotebookEdit":
		if path, ok := input["notebook_path"].(string); ok {
			details.FilePath = path
		}
	}

	return details
}

package domain

import (
	"testing"
	"time"
)

func TestActivityType_String(t *testing.T) {
	tests := []struct {
		actType  ActivityType
		expected string
	}{
		{ActivityTypeMessage, "Message"},
		{ActivityTypeToolUse, "Tool"},
		{ActivityTypeToolResult, "Result"},
		{ActivityTypeThinking, "Thinking"},
		{ActivityTypeUserPrompt, "User"},
		{ActivityTypeError, "Error"},
		{ActivityType(99), "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			got := tt.actType.String()
			if got != tt.expected {
				t.Errorf("ActivityType.String() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestActivity_FormattedTime(t *testing.T) {
	ts := time.Date(2024, 1, 15, 14, 30, 45, 0, time.UTC)
	a := &Activity{Timestamp: ts}

	expected := "14:30:45"
	got := a.FormattedTime()
	if got != expected {
		t.Errorf("FormattedTime() = %v, want %v", got, expected)
	}
}

func TestActivity_CanExpand(t *testing.T) {
	tests := []struct {
		name     string
		actType  ActivityType
		expected bool
	}{
		{"tool use can expand", ActivityTypeToolUse, true},
		{"tool result can expand", ActivityTypeToolResult, true},
		{"thinking can expand", ActivityTypeThinking, true},
		{"message cannot expand", ActivityTypeMessage, false},
		{"user prompt cannot expand", ActivityTypeUserPrompt, false},
		{"error cannot expand", ActivityTypeError, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &Activity{Type: tt.actType}
			got := a.CanExpand()
			if got != tt.expected {
				t.Errorf("CanExpand() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestActivity_GenerateSummary(t *testing.T) {
	tests := []struct {
		name     string
		activity Activity
		expected string
	}{
		{
			name: "non-tool activity with short content",
			activity: Activity{
				ToolName: "",
				Content:  "Hello, how can I help?",
			},
			expected: "Hello, how can I help?",
		},
		{
			name: "non-tool activity with long content",
			activity: Activity{
				ToolName: "",
				Content:  "This is a very long content that exceeds sixty characters and should be truncated properly",
			},
			expected: "This is a very long content that exceeds sixty characters...",
		},
		{
			name: "Edit tool",
			activity: Activity{
				ToolName: "Edit",
				Details:  ActivityDetails{FilePath: "/path/to/file.go"},
			},
			expected: "Editing file.go",
		},
		{
			name: "Write tool",
			activity: Activity{
				ToolName: "Write",
				Details:  ActivityDetails{FilePath: "/some/path/newfile.ts"},
			},
			expected: "Writing newfile.ts",
		},
		{
			name: "Read tool",
			activity: Activity{
				ToolName: "Read",
				Details:  ActivityDetails{FilePath: "/code/main.rs"},
			},
			expected: "Reading main.rs",
		},
		{
			name: "Bash tool with short command",
			activity: Activity{
				ToolName: "Bash",
				Details:  ActivityDetails{Command: "ls -la"},
			},
			expected: "$ ls -la",
		},
		{
			name: "Bash tool with long command",
			activity: Activity{
				ToolName: "Bash",
				Details:  ActivityDetails{Command: "some-very-long-command-that-exceeds-fifty-characters-and-should-be-truncated"},
			},
			expected: "$ some-very-long-command-that-exceeds-fifty-chara...",
		},
		{
			name: "Glob tool",
			activity: Activity{
				ToolName: "Glob",
				Details:  ActivityDetails{Pattern: "**/*.go"},
			},
			expected: "Glob: **/*.go",
		},
		{
			name: "Grep tool",
			activity: Activity{
				ToolName: "Grep",
				Details:  ActivityDetails{Pattern: "function\\s+\\w+"},
			},
			expected: "Grep: function\\s+\\w+",
		},
		{
			name: "Task tool",
			activity: Activity{
				ToolName: "Task",
				Details:  ActivityDetails{TaskDescription: "explore codebase"},
			},
			expected: "Task: explore codebase",
		},
		{
			name: "WebFetch tool",
			activity: Activity{
				ToolName: "WebFetch",
				Details:  ActivityDetails{URL: "https://example.com/path/to/page"},
			},
			expected: "Fetch: example.com",
		},
		{
			name: "WebSearch tool",
			activity: Activity{
				ToolName: "WebSearch",
				Details:  ActivityDetails{Query: "golang testing patterns"},
			},
			expected: "Search: golang testing patterns",
		},
		{
			name: "TodoWrite tool",
			activity: Activity{
				ToolName: "TodoWrite",
			},
			expected: "Updating todo list",
		},
		{
			name: "Unknown tool",
			activity: Activity{
				ToolName: "SomeNewTool",
			},
			expected: "Using SomeNewTool",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.activity.GenerateSummary()
			if got != tt.expected {
				t.Errorf("GenerateSummary() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestGenerateToolSummary(t *testing.T) {
	// Test cases that cover the GenerateToolSummary function directly
	tests := []struct {
		name     string
		toolName string
		details  ActivityDetails
		expected string
	}{
		{
			name:     "Edit with path",
			toolName: "Edit",
			details:  ActivityDetails{FilePath: "/full/path/to/config.yaml"},
			expected: "Editing config.yaml",
		},
		{
			name:     "WebFetch with long URL",
			toolName: "WebFetch",
			details:  ActivityDetails{URL: "https://very-long-domain-name-that-exceeds-thirty-characters.com/path"},
			expected: "Fetch: very-long-domain-name-that-...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GenerateToolSummary(tt.toolName, tt.details)
			if got != tt.expected {
				t.Errorf("GenerateToolSummary() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestExtractDomain(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		expected string
	}{
		{
			name:     "https URL",
			url:      "https://example.com/path/to/resource",
			expected: "example.com",
		},
		{
			name:     "http URL",
			url:      "http://example.com/page",
			expected: "example.com",
		},
		{
			name:     "URL with subdomain",
			url:      "https://api.example.com/v1/endpoint",
			expected: "api.example.com",
		},
		{
			name:     "URL without protocol",
			url:      "example.com/path",
			expected: "example.com",
		},
		{
			name:     "long domain truncation",
			url:      "https://very-long-domain-name-that-exceeds-thirty-characters.com/path",
			expected: "very-long-domain-name-that-...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractDomain(tt.url)
			if got != tt.expected {
				t.Errorf("extractDomain(%q) = %q, want %q", tt.url, got, tt.expected)
			}
		})
	}
}

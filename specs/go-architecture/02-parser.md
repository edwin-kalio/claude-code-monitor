# JSONL Parser Specification

## Overview

The parser reads Claude Code session files (JSONL format) and extracts structured `Activity` objects.

## Package Structure

```
internal/parser/
├── parser.go       # Parser interface
├── jsonl.go        # Line-by-line parsing
├── content.go      # Content block extraction
├── tools.go        # Tool-specific parsing
└── parser_test.go  # Tests
```

---

## Parser Interface

```go
// internal/parser/parser.go

package parser

import (
    "context"
    "io"

    "github.com/yourusername/ccm/internal/domain"
)

// Parser extracts activities from JSONL data
type Parser interface {
    // ParseLine parses a single JSONL line into activities
    ParseLine(line []byte) ([]domain.Activity, error)

    // ParseReader parses all lines from a reader
    ParseReader(ctx context.Context, r io.Reader) (<-chan ParseResult, error)
}

// ParseResult contains either activities or an error
type ParseResult struct {
    Activities []domain.Activity
    LineNumber int
    Err        error
}

// LineMetadata contains extracted metadata from a JSONL line
type LineMetadata struct {
    UUID       string
    ParentUUID string
    SessionID  string
    Timestamp  time.Time
    CWD        string
    GitBranch  string
    Usage      domain.TokenUsage
}
```

---

## JSONL Line Parser

```go
// internal/parser/jsonl.go

package parser

import (
    "bufio"
    "context"
    "io"
    "time"

    jsoniter "github.com/json-iterator/go"
    "github.com/yourusername/ccm/internal/domain"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

// JSONLParser implements the Parser interface
type JSONLParser struct{}

// NewJSONLParser creates a new parser instance
func NewJSONLParser() *JSONLParser {
    return &JSONLParser{}
}

// RawLine represents a single JSONL line structure
type RawLine struct {
    UUID       string     `json:"uuid"`
    ParentUUID *string    `json:"parentUuid"`
    SessionID  string     `json:"sessionId"`
    Version    string     `json:"version"`
    Timestamp  string     `json:"timestamp"`
    CWD        string     `json:"cwd"`
    GitBranch  *string    `json:"gitBranch"`
    Message    RawMessage `json:"message"`
}

// RawMessage represents the message field
// Note: Content can be an array of RawContent OR a plain string
type RawMessage struct {
    Role    string              `json:"role"`
    Content jsoniter.RawMessage `json:"content"` // Polymorphic: array or string
    Usage   *RawUsage           `json:"usage"`
}

// ParseContent parses the polymorphic content field
// Claude's JSONL format can have content as:
// - Array: [{"type": "text", "text": "..."}, {"type": "tool_use", ...}]
// - String: "simple text message"
func (m *RawMessage) ParseContent() []RawContent {
    if len(m.Content) == 0 {
        return nil
    }

    // Try array first (most common)
    var contents []RawContent
    if err := json.Unmarshal(m.Content, &contents); err == nil {
        return contents
    }

    // Try string (user prompts, simple messages)
    var text string
    if err := json.Unmarshal(m.Content, &text); err == nil {
        return []RawContent{{Type: "text", Text: text}}
    }

    return nil
}

// RawContent represents a content block (text, tool_use, tool_result)
type RawContent struct {
    Type      string         `json:"type"`
    Text      string         `json:"text,omitempty"`
    ID        string         `json:"id,omitempty"`
    Name      string         `json:"name,omitempty"`
    Input     map[string]any `json:"input,omitempty"`
    ToolUseID string         `json:"tool_use_id,omitempty"`
    Content   any            `json:"content,omitempty"`
    IsError   bool           `json:"is_error,omitempty"`
}

// RawUsage represents token usage
type RawUsage struct {
    InputTokens              int64 `json:"input_tokens"`
    OutputTokens             int64 `json:"output_tokens"`
    CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
    CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
}

// ParseLine parses a single JSONL line
func (p *JSONLParser) ParseLine(line []byte) ([]domain.Activity, domain.TokenUsage, error) {
    if len(line) == 0 {
        return nil, domain.TokenUsage{}, nil
    }

    var raw RawLine
    if err := json.Unmarshal(line, &raw); err != nil {
        return nil, domain.TokenUsage{}, fmt.Errorf("%w: %v", domain.ErrInvalidJSONL, err)
    }

    // Parse timestamp
    timestamp, _ := time.Parse(time.RFC3339, raw.Timestamp)

    // Extract token usage
    usage := domain.TokenUsage{}
    if raw.Message.Usage != nil {
        usage = domain.TokenUsage{
            InputTokens:      raw.Message.Usage.InputTokens,
            OutputTokens:     raw.Message.Usage.OutputTokens,
            CacheReadTokens:  raw.Message.Usage.CacheReadInputTokens,
            CacheWriteTokens: raw.Message.Usage.CacheCreationInputTokens,
        }
    }

    // Extract activities from content blocks (handles polymorphic content)
    contents := raw.Message.ParseContent()
    activities := make([]domain.Activity, 0, len(contents))
    for _, content := range contents {
        activity, err := p.parseContent(raw.SessionID, timestamp, domain.Role(raw.Message.Role), content)
        if err != nil {
            continue // Skip unparseable content blocks
        }
        if activity != nil {
            activities = append(activities, *activity)
        }
    }

    return activities, usage, nil
}

// ParseReader parses all lines from a reader with streaming
func (p *JSONLParser) ParseReader(ctx context.Context, r io.Reader) (<-chan ParseResult, error) {
    results := make(chan ParseResult, 100)

    go func() {
        defer close(results)
        scanner := bufio.NewScanner(r)
        scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024) // 1MB max line

        lineNum := 0
        for scanner.Scan() {
            lineNum++

            select {
            case <-ctx.Done():
                return
            default:
            }

            activities, _, err := p.ParseLine(scanner.Bytes())
            results <- ParseResult{
                Activities: activities,
                LineNumber: lineNum,
                Err:        err,
            }
        }

        if err := scanner.Err(); err != nil {
            results <- ParseResult{Err: err}
        }
    }()

    return results, nil
}
```

---

## Content Block Parsing

```go
// internal/parser/content.go

package parser

import (
    "github.com/yourusername/ccm/internal/domain"
)

// parseContent converts a raw content block to an Activity
func (p *JSONLParser) parseContent(
    sessionID string,
    timestamp time.Time,
    role domain.Role,
    content RawContent,
) (*domain.Activity, error) {
    switch content.Type {
    case "text":
        return p.parseTextContent(sessionID, timestamp, role, content)
    case "tool_use":
        return p.parseToolUse(sessionID, timestamp, content)
    case "tool_result":
        return p.parseToolResult(sessionID, timestamp, content)
    case "thinking":
        return p.parseThinking(sessionID, timestamp, content)
    default:
        return nil, nil // Ignore unknown types
    }
}

// parseTextContent handles text messages
func (p *JSONLParser) parseTextContent(
    sessionID string,
    timestamp time.Time,
    role domain.Role,
    content RawContent,
) (*domain.Activity, error) {
    actType := domain.ActivityTypeMessage
    if role == domain.RoleUser {
        actType = domain.ActivityTypeUserPrompt
    }

    summary := content.Text
    if len(summary) > 100 {
        summary = summary[:97] + "..."
    }

    return &domain.Activity{
        ID:        generateID(),
        SessionID: sessionID,
        Timestamp: timestamp,
        Type:      actType,
        Role:      role,
        Content:   summary,
        Details: domain.ActivityDetails{
            Raw: map[string]any{"text": content.Text},
        },
    }, nil
}

// parseToolUse handles tool invocations
func (p *JSONLParser) parseToolUse(
    sessionID string,
    timestamp time.Time,
    content RawContent,
) (*domain.Activity, error) {
    details := extractToolDetails(content.Name, content.Input)

    return &domain.Activity{
        ID:        content.ID,
        SessionID: sessionID,
        Timestamp: timestamp,
        Type:      domain.ActivityTypeToolUse,
        Role:      domain.RoleAssistant,
        ToolName:  content.Name,
        Content:   domain.GenerateSummary(content.Name, details),
        Details:   details,
    }, nil
}

// parseToolResult handles tool execution results
func (p *JSONLParser) parseToolResult(
    sessionID string,
    timestamp time.Time,
    content RawContent,
) (*domain.Activity, error) {
    resultContent := ""
    switch v := content.Content.(type) {
    case string:
        resultContent = v
    case []any:
        // Handle array content
        if len(v) > 0 {
            if m, ok := v[0].(map[string]any); ok {
                if text, ok := m["text"].(string); ok {
                    resultContent = text
                }
            }
        }
    }

    if len(resultContent) > 100 {
        resultContent = resultContent[:97] + "..."
    }

    return &domain.Activity{
        ID:        content.ToolUseID + "_result",
        SessionID: sessionID,
        Timestamp: timestamp,
        Type:      domain.ActivityTypeToolResult,
        Role:      domain.RoleAssistant,
        Content:   resultContent,
        Details: domain.ActivityDetails{
            IsError:      content.IsError,
            ErrorMessage: func() string { if content.IsError { return resultContent } return "" }(),
            Raw:          map[string]any{"content": content.Content},
        },
    }, nil
}

// parseThinking handles thinking blocks
func (p *JSONLParser) parseThinking(
    sessionID string,
    timestamp time.Time,
    content RawContent,
) (*domain.Activity, error) {
    return &domain.Activity{
        ID:        generateID(),
        SessionID: sessionID,
        Timestamp: timestamp,
        Type:      domain.ActivityTypeThinking,
        Role:      domain.RoleAssistant,
        Content:   "Thinking...",
        Details: domain.ActivityDetails{
            Raw: map[string]any{"thinking": content.Text},
        },
    }, nil
}
```

---

## Tool-Specific Extraction

```go
// internal/parser/tools.go

package parser

import (
    "path/filepath"

    "github.com/yourusername/ccm/internal/domain"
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
        if new, ok := input["new_string"].(string); ok {
            details.NewString = new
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

    case "Glob", "Grep":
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

    case "WebFetch":
        if url, ok := input["url"].(string); ok {
            details.URL = url
        }

    case "WebSearch":
        if query, ok := input["query"].(string); ok {
            details.Query = query
        }
    }

    return details
}

// generateID creates a unique activity ID
func generateID() string {
    return fmt.Sprintf("act_%d", time.Now().UnixNano())
}
```

---

## Parser Tests

```go
// internal/parser/parser_test.go

package parser_test

import (
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    "github.com/yourusername/ccm/internal/parser"
)

func TestParseLine_ToolUse(t *testing.T) {
    p := parser.NewJSONLParser()

    line := []byte(`{
        "uuid": "test-uuid",
        "sessionId": "session-123",
        "timestamp": "2026-01-21T14:32:15.000Z",
        "message": {
            "role": "assistant",
            "content": [{
                "type": "tool_use",
                "id": "tool-1",
                "name": "Edit",
                "input": {
                    "file_path": "/path/to/file.ts",
                    "old_string": "old",
                    "new_string": "new"
                }
            }],
            "usage": {"input_tokens": 100, "output_tokens": 50}
        }
    }`)

    activities, usage, err := p.ParseLine(line)

    require.NoError(t, err)
    require.Len(t, activities, 1)

    act := activities[0]
    assert.Equal(t, "tool-1", act.ID)
    assert.Equal(t, "Edit", act.ToolName)
    assert.Equal(t, "Editing file.ts", act.Content)
    assert.Equal(t, "/path/to/file.ts", act.Details.FilePath)

    assert.Equal(t, int64(100), usage.InputTokens)
    assert.Equal(t, int64(50), usage.OutputTokens)
}

func TestParseLine_InvalidJSON(t *testing.T) {
    p := parser.NewJSONLParser()

    line := []byte(`{invalid json}`)
    _, _, err := p.ParseLine(line)

    assert.ErrorIs(t, err, domain.ErrInvalidJSONL)
}

func TestParseLine_EmptyLine(t *testing.T) {
    p := parser.NewJSONLParser()

    activities, _, err := p.ParseLine([]byte{})

    assert.NoError(t, err)
    assert.Nil(t, activities)
}
```

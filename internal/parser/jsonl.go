package parser

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"time"

	jsoniter "github.com/json-iterator/go"

	"github.com/eduardolat/ccm/internal/domain"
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
type RawMessage struct {
	Role    string          `json:"role"`
	Content jsoniter.RawMessage `json:"content"` // Can be array or string
	Usage   *RawUsage       `json:"usage"`
}

// parseContent parses the content field which can be an array or a string
func (m *RawMessage) ParseContent() []RawContent {
	if len(m.Content) == 0 {
		return nil
	}

	// Try array first
	var contents []RawContent
	if err := json.Unmarshal(m.Content, &contents); err == nil {
		return contents
	}

	// Try string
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

	// Extract activities from content blocks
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

			activities, usage, err := p.ParseLine(scanner.Bytes())
			results <- ParseResult{
				Activities: activities,
				Usage:      usage,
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

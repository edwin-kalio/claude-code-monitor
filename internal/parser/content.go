package parser

import (
	"fmt"
	"time"

	"github.com/eduardolat/ccm/internal/domain"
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
		Content:   domain.GenerateToolSummary(content.Name, details),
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

	errorMessage := ""
	if content.IsError {
		errorMessage = resultContent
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
			ErrorMessage: errorMessage,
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

// generateID creates a unique activity ID
func generateID() string {
	return fmt.Sprintf("act_%d", time.Now().UnixNano())
}

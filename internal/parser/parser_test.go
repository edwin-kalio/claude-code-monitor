package parser

import (
	"context"
	"strings"
	"testing"

	"github.com/eduardolat/ccm/internal/domain"
)

func TestJSONLParser_ParseLine(t *testing.T) {
	p := NewJSONLParser()

	tests := []struct {
		name       string
		line       string
		wantResult bool
		wantType   domain.ActivityType
		wantRole   domain.Role
	}{
		{
			name:       "user message",
			line:       `{"uuid":"123","sessionId":"sess1","timestamp":"2024-01-15T10:00:00Z","message":{"role":"user","content":[{"type":"text","text":"Hello Claude"}]}}`,
			wantResult: true,
			wantType:   domain.ActivityTypeUserPrompt,
			wantRole:   domain.RoleUser,
		},
		{
			name:       "assistant text message",
			line:       `{"uuid":"124","sessionId":"sess1","timestamp":"2024-01-15T10:00:01Z","message":{"role":"assistant","content":[{"type":"text","text":"Hello! How can I help?"}]}}`,
			wantResult: true,
			wantType:   domain.ActivityTypeMessage,
			wantRole:   domain.RoleAssistant,
		},
		{
			name:       "tool use",
			line:       `{"uuid":"125","sessionId":"sess1","timestamp":"2024-01-15T10:00:02Z","message":{"role":"assistant","content":[{"type":"tool_use","id":"toolu_123","name":"Read","input":{"file_path":"/test.go"}}]}}`,
			wantResult: true,
			wantType:   domain.ActivityTypeToolUse,
			wantRole:   domain.RoleAssistant,
		},
		{
			name:       "empty line",
			line:       "",
			wantResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			activities, _, err := p.ParseLine([]byte(tt.line))
			if err != nil {
				t.Errorf("ParseLine() error = %v", err)
				return
			}

			if tt.wantResult {
				if len(activities) == 0 {
					t.Error("ParseLine() expected activities, got none")
					return
				}
				act := activities[0]
				if act.Type != tt.wantType {
					t.Errorf("ParseLine() activity type = %v, want %v", act.Type, tt.wantType)
				}
				if act.Role != tt.wantRole {
					t.Errorf("ParseLine() activity role = %v, want %v", act.Role, tt.wantRole)
				}
			} else {
				if len(activities) > 0 {
					t.Errorf("ParseLine() expected no activities, got %d", len(activities))
				}
			}
		})
	}
}

func TestJSONLParser_ParseReader(t *testing.T) {
	input := strings.Join([]string{
		`{"uuid":"1","sessionId":"sess1","timestamp":"2024-01-15T10:00:00Z","message":{"role":"user","content":[{"type":"text","text":"Test"}]}}`,
		`{"uuid":"2","sessionId":"sess1","timestamp":"2024-01-15T10:00:01Z","message":{"role":"assistant","content":[{"type":"text","text":"Response"}]}}`,
	}, "\n")

	p := NewJSONLParser()
	ctx := context.Background()
	resultsCh, err := p.ParseReader(ctx, strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseReader() error = %v", err)
	}

	var results []ParseResult
	for r := range resultsCh {
		results = append(results, r)
	}

	if len(results) != 2 {
		t.Errorf("ParseReader() got %d results, want 2", len(results))
	}

	// Check first result is user message
	if len(results) > 0 && len(results[0].Activities) > 0 {
		if results[0].Activities[0].Type != domain.ActivityTypeUserPrompt {
			t.Errorf("First activity type = %v, want %v", results[0].Activities[0].Type, domain.ActivityTypeUserPrompt)
		}
	}

	// Check second result is assistant message
	if len(results) > 1 && len(results[1].Activities) > 0 {
		if results[1].Activities[0].Type != domain.ActivityTypeMessage {
			t.Errorf("Second activity type = %v, want %v", results[1].Activities[0].Type, domain.ActivityTypeMessage)
		}
	}
}

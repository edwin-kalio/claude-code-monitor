package watcher

import (
	"testing"
)

func TestEventType_String(t *testing.T) {
	tests := []struct {
		eventType EventType
		expected  string
	}{
		{EventTypeSessionNew, "session_new"},
		{EventTypeSessionDeleted, "session_deleted"},
		{EventTypeActivityNew, "activity_new"},
		{EventTypeError, "error"},
		{EventType(99), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			got := tt.eventType.String()
			if got != tt.expected {
				t.Errorf("EventType.String() = %v, want %v", got, tt.expected)
			}
		})
	}
}

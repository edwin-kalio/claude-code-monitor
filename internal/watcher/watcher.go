// Package watcher monitors Claude Code session files for changes
package watcher

import (
	"context"

	"github.com/eduardolat/ccm/internal/domain"
)

// Watcher monitors Claude Code session files
type Watcher interface {
	// Watch starts watching and returns a channel of events
	Watch(ctx context.Context) (<-chan Event, error)

	// Discover finds existing sessions without watching
	Discover() ([]domain.Session, error)
}

// Event represents a file system event
type Event struct {
	Type      EventType
	Session   *domain.Session   // For new/deleted sessions
	Activity  *domain.Activity  // For new activities
	Usage     *domain.TokenUsage // Token usage from this event
	SessionID string             // Session that was updated
	Error     error              // For error events
}

// EventType categorizes watcher events
type EventType int

const (
	EventTypeSessionNew EventType = iota
	EventTypeSessionDeleted
	EventTypeActivityNew
	EventTypeError
)

func (et EventType) String() string {
	switch et {
	case EventTypeSessionNew:
		return "session_new"
	case EventTypeSessionDeleted:
		return "session_deleted"
	case EventTypeActivityNew:
		return "activity_new"
	case EventTypeError:
		return "error"
	default:
		return "unknown"
	}
}

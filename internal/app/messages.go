// Package app provides the main Bubbletea application model
package app

import (
	"time"

	"github.com/eduardolat/ccm/internal/store"
)

// StoreEventMsg wraps store events for Bubbletea
type StoreEventMsg struct {
	Event store.StoreEvent
}

// TickMsg is sent every second for clock updates
type TickMsg time.Time

// ErrorMsg indicates an error occurred
type ErrorMsg struct {
	Err error
}

func (e ErrorMsg) Error() string {
	return e.Err.Error()
}

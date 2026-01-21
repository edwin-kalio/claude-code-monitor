// Package store manages application state
package store

import (
	"github.com/eduardolat/ccm/internal/domain"
	"github.com/eduardolat/ccm/internal/watcher"
)

// Store manages application state
type Store interface {
	// Session operations
	GetSession(id string) (*domain.Session, bool)
	GetSessions() []domain.Session
	GetActiveSession() *domain.Session
	SetActiveSession(id string)

	// Activity operations
	GetActivities(sessionID string) []domain.Activity
	GetRecentActivities(sessionID string, limit int) []domain.Activity

	// State queries
	GetState() State

	// Event handling
	HandleEvent(event watcher.Event)

	// Subscriptions
	Subscribe() <-chan StoreEvent
}

// State represents the complete application state
type State struct {
	Sessions        map[string]*domain.Session
	ActiveSessionID string
	Activities      map[string][]domain.Activity
	DisplayMode     domain.DisplayMode
	FilterText      string
	IsLoading       bool
	Error           error
}

// StoreEvent notifies subscribers of state changes
type StoreEvent struct {
	Type      StoreEventType
	SessionID string
	Activity  *domain.Activity
}

// StoreEventType categorizes store events
type StoreEventType int

const (
	StoreEventSessionAdded StoreEventType = iota
	StoreEventSessionRemoved
	StoreEventSessionUpdated
	StoreEventActivityAdded
	StoreEventActiveSessionChanged
	StoreEventFilterChanged
	StoreEventError
)

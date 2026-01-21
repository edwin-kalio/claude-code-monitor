package store

import (
	"sort"
	"sync"

	"github.com/eduardolat/ccm/internal/domain"
	"github.com/eduardolat/ccm/internal/watcher"
)

// MemoryStore is an in-memory Store implementation
type MemoryStore struct {
	mu sync.RWMutex

	sessions        map[string]*domain.Session
	activeSessionID string
	activities      map[string][]domain.Activity
	displayMode     domain.DisplayMode
	filterText      string
	isLoading       bool
	lastError       error

	// Subscription management
	subscribers []chan StoreEvent
	subMu       sync.Mutex

	// Configuration
	maxActivities int // Max activities per session (ring buffer)
}

// MemoryStoreConfig configures the store
type MemoryStoreConfig struct {
	MaxActivitiesPerSession int // Default: 1000
}

// NewMemoryStore creates a new in-memory store
func NewMemoryStore(cfg MemoryStoreConfig) *MemoryStore {
	if cfg.MaxActivitiesPerSession == 0 {
		cfg.MaxActivitiesPerSession = 1000
	}

	return &MemoryStore{
		sessions:      make(map[string]*domain.Session),
		activities:    make(map[string][]domain.Activity),
		maxActivities: cfg.MaxActivitiesPerSession,
	}
}

// GetSession returns a session by ID
func (s *MemoryStore) GetSession(id string) (*domain.Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[id]
	return session, ok
}

// GetSessions returns all sessions sorted by last activity
func (s *MemoryStore) GetSessions() []domain.Session {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sessions := make([]domain.Session, 0, len(s.sessions))
	for _, session := range s.sessions {
		sessions = append(sessions, *session)
	}

	// Sort by last activity (most recent first)
	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].LastActivity.After(sessions[j].LastActivity)
	})

	return sessions
}

// GetActiveSession returns the currently selected session
func (s *MemoryStore) GetActiveSession() *domain.Session {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.activeSessionID == "" {
		return nil
	}
	return s.sessions[s.activeSessionID]
}

// SetActiveSession sets the currently selected session
func (s *MemoryStore) SetActiveSession(id string) {
	s.mu.Lock()
	s.activeSessionID = id
	s.mu.Unlock()

	s.notify(StoreEvent{
		Type:      StoreEventActiveSessionChanged,
		SessionID: id,
	})
}

// GetActivities returns all activities for a session
func (s *MemoryStore) GetActivities(sessionID string) []domain.Activity {
	s.mu.RLock()
	defer s.mu.RUnlock()

	acts, ok := s.activities[sessionID]
	if !ok {
		return nil
	}

	// Return a copy
	result := make([]domain.Activity, len(acts))
	copy(result, acts)
	return result
}

// GetRecentActivities returns the N most recent activities
func (s *MemoryStore) GetRecentActivities(sessionID string, limit int) []domain.Activity {
	s.mu.RLock()
	defer s.mu.RUnlock()

	acts, ok := s.activities[sessionID]
	if !ok {
		return nil
	}

	if limit >= len(acts) {
		result := make([]domain.Activity, len(acts))
		copy(result, acts)
		return result
	}

	// Return last N activities
	start := len(acts) - limit
	result := make([]domain.Activity, limit)
	copy(result, acts[start:])
	return result
}

// GetState returns the complete state snapshot
func (s *MemoryStore) GetState() State {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Copy sessions map
	sessions := make(map[string]*domain.Session)
	for k, v := range s.sessions {
		session := *v // Copy
		sessions[k] = &session
	}

	// Copy activities map
	activities := make(map[string][]domain.Activity)
	for k, v := range s.activities {
		acts := make([]domain.Activity, len(v))
		copy(acts, v)
		activities[k] = acts
	}

	return State{
		Sessions:        sessions,
		ActiveSessionID: s.activeSessionID,
		Activities:      activities,
		DisplayMode:     s.displayMode,
		FilterText:      s.filterText,
		IsLoading:       s.isLoading,
		Error:           s.lastError,
	}
}

// HandleEvent processes watcher events
func (s *MemoryStore) HandleEvent(event watcher.Event) {
	switch event.Type {
	case watcher.EventTypeSessionNew:
		s.addSession(event.Session)

	case watcher.EventTypeSessionDeleted:
		s.removeSession(event.SessionID)

	case watcher.EventTypeActivityNew:
		s.addActivity(event.SessionID, event.Activity, event.Usage)

	case watcher.EventTypeError:
		s.setError(event.Error)
	}
}

// addSession adds a new session
func (s *MemoryStore) addSession(session *domain.Session) {
	s.mu.Lock()
	s.sessions[session.ID] = session
	s.activities[session.ID] = make([]domain.Activity, 0)

	// Auto-select if first session
	if s.activeSessionID == "" {
		s.activeSessionID = session.ID
	}
	s.mu.Unlock()

	s.notify(StoreEvent{
		Type:      StoreEventSessionAdded,
		SessionID: session.ID,
	})
}

// removeSession removes a session
func (s *MemoryStore) removeSession(sessionID string) {
	s.mu.Lock()
	delete(s.sessions, sessionID)
	delete(s.activities, sessionID)

	// Clear active if it was the removed session
	if s.activeSessionID == sessionID {
		s.activeSessionID = ""
		// Select first available session
		for id := range s.sessions {
			s.activeSessionID = id
			break
		}
	}
	s.mu.Unlock()

	s.notify(StoreEvent{
		Type:      StoreEventSessionRemoved,
		SessionID: sessionID,
	})
}

// addActivity adds a new activity to a session
func (s *MemoryStore) addActivity(sessionID string, activity *domain.Activity, usage *domain.TokenUsage) {
	s.mu.Lock()

	// Update session metadata
	if session, ok := s.sessions[sessionID]; ok {
		session.LastActivity = activity.Timestamp

		// Update token usage
		if usage != nil {
			session.TokenUsage.Add(*usage)
		}

		// Update tool counts
		if activity.ToolName != "" {
			if session.ToolCounts == nil {
				session.ToolCounts = make(map[string]int)
			}
			session.ToolCounts[activity.ToolName]++
		}
	}

	// Add activity with ring buffer behavior
	acts := s.activities[sessionID]
	acts = append(acts, *activity)
	if len(acts) > s.maxActivities {
		acts = acts[1:] // Remove oldest
	}
	s.activities[sessionID] = acts

	s.mu.Unlock()

	s.notify(StoreEvent{
		Type:      StoreEventActivityAdded,
		SessionID: sessionID,
		Activity:  activity,
	})
}

// setError records an error
func (s *MemoryStore) setError(err error) {
	s.mu.Lock()
	s.lastError = err
	s.mu.Unlock()

	s.notify(StoreEvent{
		Type: StoreEventError,
	})
}

// Subscribe returns a channel for state change notifications
func (s *MemoryStore) Subscribe() <-chan StoreEvent {
	ch := make(chan StoreEvent, 100)

	s.subMu.Lock()
	s.subscribers = append(s.subscribers, ch)
	s.subMu.Unlock()

	return ch
}

// Unsubscribe removes a subscriber
func (s *MemoryStore) Unsubscribe(ch <-chan StoreEvent) {
	s.subMu.Lock()
	defer s.subMu.Unlock()

	for i, sub := range s.subscribers {
		if sub == ch {
			s.subscribers = append(s.subscribers[:i], s.subscribers[i+1:]...)
			close(sub)
			return
		}
	}
}

// notify sends an event to all subscribers
func (s *MemoryStore) notify(event StoreEvent) {
	s.subMu.Lock()
	defer s.subMu.Unlock()

	for _, ch := range s.subscribers {
		select {
		case ch <- event:
		default:
			// Channel full, skip (non-blocking)
		}
	}
}

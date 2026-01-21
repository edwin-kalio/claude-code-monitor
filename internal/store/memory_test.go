package store

import (
	"testing"
	"time"

	"github.com/eduardolat/ccm/internal/domain"
	"github.com/eduardolat/ccm/internal/watcher"
)

func TestNewMemoryStore(t *testing.T) {
	t.Run("default configuration", func(t *testing.T) {
		store := NewMemoryStore(MemoryStoreConfig{})
		if store == nil {
			t.Fatal("NewMemoryStore() returned nil")
		}
		if store.maxActivities != 1000 {
			t.Errorf("default maxActivities = %d, want 1000", store.maxActivities)
		}
	})

	t.Run("custom configuration", func(t *testing.T) {
		store := NewMemoryStore(MemoryStoreConfig{
			MaxActivitiesPerSession: 500,
		})
		if store.maxActivities != 500 {
			t.Errorf("maxActivities = %d, want 500", store.maxActivities)
		}
	})
}

func TestMemoryStore_SessionOperations(t *testing.T) {
	store := NewMemoryStore(MemoryStoreConfig{})

	// Get non-existent session
	_, ok := store.GetSession("nonexistent")
	if ok {
		t.Error("GetSession() for non-existent ID should return false")
	}

	// Add session via HandleEvent
	session := &domain.Session{
		ID:           "session1",
		DisplayName:  "test/project",
		ProjectPath:  "/Users/test/project",
		LastActivity: time.Now(),
		ToolCounts:   make(map[string]int),
	}
	store.HandleEvent(watcher.Event{
		Type:    watcher.EventTypeSessionNew,
		Session: session,
	})

	// Get added session
	got, ok := store.GetSession("session1")
	if !ok {
		t.Fatal("GetSession() after add should return true")
	}
	if got.ID != "session1" {
		t.Errorf("GetSession() ID = %v, want session1", got.ID)
	}

	// First session should be auto-selected
	active := store.GetActiveSession()
	if active == nil {
		t.Fatal("GetActiveSession() should not be nil after adding session")
	}
	if active.ID != "session1" {
		t.Errorf("GetActiveSession() ID = %v, want session1", active.ID)
	}
}

func TestMemoryStore_GetSessions(t *testing.T) {
	store := NewMemoryStore(MemoryStoreConfig{})

	// Add multiple sessions
	now := time.Now()
	sessions := []*domain.Session{
		{ID: "old", DisplayName: "old", LastActivity: now.Add(-1 * time.Hour), ToolCounts: make(map[string]int)},
		{ID: "newest", DisplayName: "newest", LastActivity: now, ToolCounts: make(map[string]int)},
		{ID: "middle", DisplayName: "middle", LastActivity: now.Add(-30 * time.Minute), ToolCounts: make(map[string]int)},
	}

	for _, s := range sessions {
		store.HandleEvent(watcher.Event{
			Type:    watcher.EventTypeSessionNew,
			Session: s,
		})
	}

	// Get all sessions - should be sorted by last activity
	got := store.GetSessions()
	if len(got) != 3 {
		t.Fatalf("GetSessions() returned %d sessions, want 3", len(got))
	}

	// Check order (most recent first)
	if got[0].ID != "newest" {
		t.Errorf("First session = %v, want newest", got[0].ID)
	}
	if got[1].ID != "middle" {
		t.Errorf("Second session = %v, want middle", got[1].ID)
	}
	if got[2].ID != "old" {
		t.Errorf("Third session = %v, want old", got[2].ID)
	}
}

func TestMemoryStore_SetActiveSession(t *testing.T) {
	store := NewMemoryStore(MemoryStoreConfig{})

	// Subscribe to events
	events := store.Subscribe()

	// Add two sessions
	store.HandleEvent(watcher.Event{
		Type:    watcher.EventTypeSessionNew,
		Session: &domain.Session{ID: "session1", ToolCounts: make(map[string]int)},
	})
	store.HandleEvent(watcher.Event{
		Type:    watcher.EventTypeSessionNew,
		Session: &domain.Session{ID: "session2", ToolCounts: make(map[string]int)},
	})

	// Drain initial events
	drainEvents(events, 2, 100*time.Millisecond)

	// Set active session
	store.SetActiveSession("session2")

	// Verify
	active := store.GetActiveSession()
	if active.ID != "session2" {
		t.Errorf("GetActiveSession() = %v, want session2", active.ID)
	}

	// Should receive ActiveSessionChanged event
	select {
	case evt := <-events:
		if evt.Type != StoreEventActiveSessionChanged {
			t.Errorf("Expected StoreEventActiveSessionChanged, got %v", evt.Type)
		}
		if evt.SessionID != "session2" {
			t.Errorf("Event SessionID = %v, want session2", evt.SessionID)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Timeout waiting for ActiveSessionChanged event")
	}
}

func TestMemoryStore_ActivityOperations(t *testing.T) {
	store := NewMemoryStore(MemoryStoreConfig{MaxActivitiesPerSession: 5})

	// Add session
	store.HandleEvent(watcher.Event{
		Type:    watcher.EventTypeSessionNew,
		Session: &domain.Session{ID: "session1", ToolCounts: make(map[string]int)},
	})

	// Add activities
	for i := 0; i < 3; i++ {
		store.HandleEvent(watcher.Event{
			Type:      watcher.EventTypeActivityNew,
			SessionID: "session1",
			Activity: &domain.Activity{
				ID:        string(rune('a' + i)),
				Timestamp: time.Now(),
			},
		})
	}

	// Get all activities
	activities := store.GetActivities("session1")
	if len(activities) != 3 {
		t.Errorf("GetActivities() returned %d activities, want 3", len(activities))
	}

	// Get recent activities
	recent := store.GetRecentActivities("session1", 2)
	if len(recent) != 2 {
		t.Errorf("GetRecentActivities(2) returned %d activities, want 2", len(recent))
	}

	// Get more than available
	all := store.GetRecentActivities("session1", 100)
	if len(all) != 3 {
		t.Errorf("GetRecentActivities(100) returned %d activities, want 3", len(all))
	}

	// Get activities for non-existent session
	nonExistent := store.GetActivities("nonexistent")
	if len(nonExistent) != 0 {
		t.Errorf("GetActivities(nonexistent) returned %d activities, want 0", len(nonExistent))
	}
}

func TestMemoryStore_RingBuffer(t *testing.T) {
	store := NewMemoryStore(MemoryStoreConfig{MaxActivitiesPerSession: 3})

	// Add session
	store.HandleEvent(watcher.Event{
		Type:    watcher.EventTypeSessionNew,
		Session: &domain.Session{ID: "session1", ToolCounts: make(map[string]int)},
	})

	// Add 5 activities (should keep only last 3)
	for i := 0; i < 5; i++ {
		store.HandleEvent(watcher.Event{
			Type:      watcher.EventTypeActivityNew,
			SessionID: "session1",
			Activity: &domain.Activity{
				ID:        string(rune('a' + i)), // a, b, c, d, e
				Timestamp: time.Now(),
			},
		})
	}

	activities := store.GetActivities("session1")
	if len(activities) != 3 {
		t.Fatalf("Ring buffer should keep only 3 activities, got %d", len(activities))
	}

	// Should have c, d, e (oldest a, b removed)
	if activities[0].ID != "c" {
		t.Errorf("First activity ID = %v, want c", activities[0].ID)
	}
	if activities[2].ID != "e" {
		t.Errorf("Last activity ID = %v, want e", activities[2].ID)
	}
}

func TestMemoryStore_TokenUsageTracking(t *testing.T) {
	store := NewMemoryStore(MemoryStoreConfig{})

	// Add session
	store.HandleEvent(watcher.Event{
		Type:    watcher.EventTypeSessionNew,
		Session: &domain.Session{ID: "session1", ToolCounts: make(map[string]int)},
	})

	// Add activities with token usage
	usage1 := &domain.TokenUsage{InputTokens: 100, OutputTokens: 50}
	store.HandleEvent(watcher.Event{
		Type:      watcher.EventTypeActivityNew,
		SessionID: "session1",
		Activity:  &domain.Activity{ID: "act1", Timestamp: time.Now()},
		Usage:     usage1,
	})

	usage2 := &domain.TokenUsage{InputTokens: 200, OutputTokens: 100}
	store.HandleEvent(watcher.Event{
		Type:      watcher.EventTypeActivityNew,
		SessionID: "session1",
		Activity:  &domain.Activity{ID: "act2", Timestamp: time.Now()},
		Usage:     usage2,
	})

	// Check accumulated tokens
	session, _ := store.GetSession("session1")
	if session.TokenUsage.InputTokens != 300 {
		t.Errorf("InputTokens = %d, want 300", session.TokenUsage.InputTokens)
	}
	if session.TokenUsage.OutputTokens != 150 {
		t.Errorf("OutputTokens = %d, want 150", session.TokenUsage.OutputTokens)
	}
}

func TestMemoryStore_ToolCountTracking(t *testing.T) {
	store := NewMemoryStore(MemoryStoreConfig{})

	// Add session
	store.HandleEvent(watcher.Event{
		Type:    watcher.EventTypeSessionNew,
		Session: &domain.Session{ID: "session1", ToolCounts: make(map[string]int)},
	})

	// Add tool activities
	tools := []string{"Read", "Edit", "Read", "Bash", "Read"}
	for i, tool := range tools {
		store.HandleEvent(watcher.Event{
			Type:      watcher.EventTypeActivityNew,
			SessionID: "session1",
			Activity: &domain.Activity{
				ID:       string(rune('a' + i)),
				ToolName: tool,
			},
		})
	}

	session, _ := store.GetSession("session1")
	if session.ToolCounts["Read"] != 3 {
		t.Errorf("Read count = %d, want 3", session.ToolCounts["Read"])
	}
	if session.ToolCounts["Edit"] != 1 {
		t.Errorf("Edit count = %d, want 1", session.ToolCounts["Edit"])
	}
	if session.ToolCounts["Bash"] != 1 {
		t.Errorf("Bash count = %d, want 1", session.ToolCounts["Bash"])
	}
}

func TestMemoryStore_RemoveSession(t *testing.T) {
	store := NewMemoryStore(MemoryStoreConfig{})

	// Add two sessions
	store.HandleEvent(watcher.Event{
		Type:    watcher.EventTypeSessionNew,
		Session: &domain.Session{ID: "session1", ToolCounts: make(map[string]int)},
	})
	store.HandleEvent(watcher.Event{
		Type:    watcher.EventTypeSessionNew,
		Session: &domain.Session{ID: "session2", ToolCounts: make(map[string]int)},
	})

	// Set active to session1
	store.SetActiveSession("session1")

	// Remove session1
	store.HandleEvent(watcher.Event{
		Type:      watcher.EventTypeSessionDeleted,
		SessionID: "session1",
	})

	// session1 should be gone
	_, ok := store.GetSession("session1")
	if ok {
		t.Error("Session1 should be removed")
	}

	// Active session should switch to session2
	active := store.GetActiveSession()
	if active == nil || active.ID != "session2" {
		t.Error("Active session should switch to session2")
	}

	sessions := store.GetSessions()
	if len(sessions) != 1 {
		t.Errorf("GetSessions() returned %d sessions, want 1", len(sessions))
	}
}

func TestMemoryStore_Subscribe(t *testing.T) {
	store := NewMemoryStore(MemoryStoreConfig{})

	// Subscribe
	ch := store.Subscribe()

	// Add session
	store.HandleEvent(watcher.Event{
		Type:    watcher.EventTypeSessionNew,
		Session: &domain.Session{ID: "session1", ToolCounts: make(map[string]int)},
	})

	// Should receive event
	select {
	case evt := <-ch:
		if evt.Type != StoreEventSessionAdded {
			t.Errorf("Event type = %v, want StoreEventSessionAdded", evt.Type)
		}
		if evt.SessionID != "session1" {
			t.Errorf("Event SessionID = %v, want session1", evt.SessionID)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Timeout waiting for event")
	}
}

func TestMemoryStore_GetState(t *testing.T) {
	store := NewMemoryStore(MemoryStoreConfig{})

	// Add session and activity
	store.HandleEvent(watcher.Event{
		Type:    watcher.EventTypeSessionNew,
		Session: &domain.Session{ID: "session1", ToolCounts: make(map[string]int)},
	})
	store.HandleEvent(watcher.Event{
		Type:      watcher.EventTypeActivityNew,
		SessionID: "session1",
		Activity:  &domain.Activity{ID: "act1"},
	})

	state := store.GetState()

	// Verify state snapshot
	if len(state.Sessions) != 1 {
		t.Errorf("State.Sessions has %d entries, want 1", len(state.Sessions))
	}
	if state.ActiveSessionID != "session1" {
		t.Errorf("State.ActiveSessionID = %v, want session1", state.ActiveSessionID)
	}
	if len(state.Activities["session1"]) != 1 {
		t.Errorf("State.Activities has %d entries, want 1", len(state.Activities["session1"]))
	}
}

func TestMemoryStore_Unsubscribe(t *testing.T) {
	store := NewMemoryStore(MemoryStoreConfig{})

	// Subscribe
	ch := store.Subscribe()

	// Unsubscribe
	store.Unsubscribe(ch)

	// Channel should be closed
	_, ok := <-ch
	if ok {
		t.Error("Channel should be closed after unsubscribe")
	}
}

func TestMemoryStore_HandleError(t *testing.T) {
	store := NewMemoryStore(MemoryStoreConfig{})
	ch := store.Subscribe()

	// Send error event
	testErr := domain.ErrSessionNotFound
	store.HandleEvent(watcher.Event{
		Type:  watcher.EventTypeError,
		Error: testErr,
	})

	// Should receive error event
	select {
	case evt := <-ch:
		if evt.Type != StoreEventError {
			t.Errorf("Event type = %v, want StoreEventError", evt.Type)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Timeout waiting for error event")
	}

	// Error should be in state
	state := store.GetState()
	if state.Error != testErr {
		t.Errorf("State.Error = %v, want %v", state.Error, testErr)
	}
}

// Helper to drain events
func drainEvents(ch <-chan StoreEvent, count int, timeout time.Duration) {
	deadline := time.After(timeout)
	for i := 0; i < count; i++ {
		select {
		case <-ch:
		case <-deadline:
			return
		}
	}
}

package watcher

import (
	"sync"
)

// Tracker maintains file read positions for incremental reading
type Tracker struct {
	mu        sync.RWMutex
	positions map[string]int64
}

// NewTracker creates a new position tracker
func NewTracker() *Tracker {
	return &Tracker{
		positions: make(map[string]int64),
	}
}

// GetPosition returns the last read position for a file
func (t *Tracker) GetPosition(path string) int64 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.positions[path]
}

// SetPosition updates the read position for a file
func (t *Tracker) SetPosition(path string, pos int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.positions[path] = pos
}

// Remove deletes tracking for a file
func (t *Tracker) Remove(path string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.positions, path)
}

// Clear removes all tracked positions
func (t *Tracker) Clear() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.positions = make(map[string]int64)
}

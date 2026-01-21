package watcher

import (
	"sync"
	"testing"
)

func TestNewTracker(t *testing.T) {
	tracker := NewTracker()
	if tracker == nil {
		t.Error("NewTracker() returned nil")
	}
	if tracker.positions == nil {
		t.Error("NewTracker() did not initialize positions map")
	}
}

func TestTracker_GetSetPosition(t *testing.T) {
	tracker := NewTracker()

	// Get non-existent returns 0
	pos := tracker.GetPosition("/nonexistent/file.jsonl")
	if pos != 0 {
		t.Errorf("GetPosition() for unknown file = %d, want 0", pos)
	}

	// Set and get
	tracker.SetPosition("/path/to/file.jsonl", 1234)
	pos = tracker.GetPosition("/path/to/file.jsonl")
	if pos != 1234 {
		t.Errorf("GetPosition() = %d, want 1234", pos)
	}

	// Update position
	tracker.SetPosition("/path/to/file.jsonl", 5678)
	pos = tracker.GetPosition("/path/to/file.jsonl")
	if pos != 5678 {
		t.Errorf("GetPosition() after update = %d, want 5678", pos)
	}
}

func TestTracker_Remove(t *testing.T) {
	tracker := NewTracker()

	tracker.SetPosition("/file1.jsonl", 100)
	tracker.SetPosition("/file2.jsonl", 200)

	// Verify both exist
	if tracker.GetPosition("/file1.jsonl") != 100 {
		t.Error("file1 position not set correctly")
	}
	if tracker.GetPosition("/file2.jsonl") != 200 {
		t.Error("file2 position not set correctly")
	}

	// Remove file1
	tracker.Remove("/file1.jsonl")

	// file1 should return 0 now
	if tracker.GetPosition("/file1.jsonl") != 0 {
		t.Error("file1 position should be 0 after removal")
	}

	// file2 should be unchanged
	if tracker.GetPosition("/file2.jsonl") != 200 {
		t.Error("file2 position should be unchanged")
	}

	// Remove non-existent file should not panic
	tracker.Remove("/nonexistent.jsonl")
}

func TestTracker_Clear(t *testing.T) {
	tracker := NewTracker()

	tracker.SetPosition("/file1.jsonl", 100)
	tracker.SetPosition("/file2.jsonl", 200)
	tracker.SetPosition("/file3.jsonl", 300)

	// Clear all
	tracker.Clear()

	// All should return 0
	if tracker.GetPosition("/file1.jsonl") != 0 {
		t.Error("file1 should be 0 after clear")
	}
	if tracker.GetPosition("/file2.jsonl") != 0 {
		t.Error("file2 should be 0 after clear")
	}
	if tracker.GetPosition("/file3.jsonl") != 0 {
		t.Error("file3 should be 0 after clear")
	}
}

func TestTracker_Concurrency(t *testing.T) {
	tracker := NewTracker()
	const numGoroutines = 100
	const numOperations = 100

	var wg sync.WaitGroup
	wg.Add(numGoroutines * 3)

	// Concurrent writers
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numOperations; j++ {
				tracker.SetPosition("/concurrent/file.jsonl", int64(id*numOperations+j))
			}
		}(i)
	}

	// Concurrent readers
	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < numOperations; j++ {
				_ = tracker.GetPosition("/concurrent/file.jsonl")
			}
		}()
	}

	// Concurrent removers (different files)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			path := "/remove/file" + string(rune('A'+id%26)) + ".jsonl"
			tracker.SetPosition(path, int64(id))
			tracker.Remove(path)
		}(i)
	}

	// Should complete without deadlock or data race
	wg.Wait()
}

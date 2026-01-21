package watcher

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewFSWatcher(t *testing.T) {
	t.Run("default configuration", func(t *testing.T) {
		w, err := NewFSWatcher(FSWatcherConfig{})
		if err != nil {
			t.Fatalf("NewFSWatcher() error = %v", err)
		}
		if w == nil {
			t.Fatal("NewFSWatcher() returned nil")
		}

		// Check defaults were applied
		if w.debounce != 100*time.Millisecond {
			t.Errorf("default debounce = %v, want 100ms", w.debounce)
		}
		if w.maxAge != 24*time.Hour {
			t.Errorf("default maxAge = %v, want 24h", w.maxAge)
		}
	})

	t.Run("custom configuration", func(t *testing.T) {
		tmpDir := t.TempDir()
		w, err := NewFSWatcher(FSWatcherConfig{
			ProjectsDir: tmpDir,
			Debounce:    200 * time.Millisecond,
			MaxAge:      48 * time.Hour,
		})
		if err != nil {
			t.Fatalf("NewFSWatcher() error = %v", err)
		}

		if w.projectsDir != tmpDir {
			t.Errorf("projectsDir = %v, want %v", w.projectsDir, tmpDir)
		}
		if w.debounce != 200*time.Millisecond {
			t.Errorf("debounce = %v, want 200ms", w.debounce)
		}
		if w.maxAge != 48*time.Hour {
			t.Errorf("maxAge = %v, want 48h", w.maxAge)
		}
	})
}

func TestFSWatcher_Watch_NonExistentDir(t *testing.T) {
	// Create watcher with non-existent directory
	w, err := NewFSWatcher(FSWatcherConfig{
		ProjectsDir: "/non/existent/path/that/does/not/exist",
	})
	if err != nil {
		t.Fatalf("NewFSWatcher() error = %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	events, err := w.Watch(ctx)
	if err != nil {
		t.Fatalf("Watch() error = %v", err)
	}

	// Should return empty events channel without error
	select {
	case event, ok := <-events:
		if ok {
			t.Errorf("Watch() with non-existent dir received unexpected event: %v", event.Type)
		}
	case <-ctx.Done():
		// Expected - context timeout with no events
	}
}

func TestFSWatcher_Watch_EmptyDir(t *testing.T) {
	tmpDir := t.TempDir()

	w, err := NewFSWatcher(FSWatcherConfig{
		ProjectsDir: tmpDir,
	})
	if err != nil {
		t.Fatalf("NewFSWatcher() error = %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	events, err := w.Watch(ctx)
	if err != nil {
		t.Fatalf("Watch() error = %v", err)
	}

	// Should work but produce no session events
	var sessionEvents int
	timeout := time.After(150 * time.Millisecond)
	for {
		select {
		case event, ok := <-events:
			if !ok {
				return
			}
			if event.Type == EventTypeSessionNew {
				sessionEvents++
			}
		case <-timeout:
			if sessionEvents != 0 {
				t.Errorf("Watch() on empty dir got %d session events, want 0", sessionEvents)
			}
			cancel()
			return
		}
	}
}

func TestFSWatcher_Discover_EmptyDir(t *testing.T) {
	tmpDir := t.TempDir()

	w, err := NewFSWatcher(FSWatcherConfig{
		ProjectsDir: tmpDir,
	})
	if err != nil {
		t.Fatalf("NewFSWatcher() error = %v", err)
	}

	sessions, err := w.Discover()
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}

	if len(sessions) != 0 {
		t.Errorf("Discover() on empty dir returned %d sessions, want 0", len(sessions))
	}
}

func TestFSWatcher_Discover_NonExistentDir(t *testing.T) {
	w, err := NewFSWatcher(FSWatcherConfig{
		ProjectsDir: "/non/existent/path",
	})
	if err != nil {
		t.Fatalf("NewFSWatcher() error = %v", err)
	}

	sessions, err := w.Discover()
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}

	// Should return empty list without error
	if len(sessions) != 0 {
		t.Errorf("Discover() on non-existent dir returned %d sessions, want 0", len(sessions))
	}
}

func TestFSWatcher_Discover_WithSessions(t *testing.T) {
	tmpDir := t.TempDir()

	// Create project directory structure
	projectDir := filepath.Join(tmpDir, "-Users-Test-Projects-myapp")
	err := os.MkdirAll(projectDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create project dir: %v", err)
	}

	// Create a session file
	sessionFile := filepath.Join(projectDir, "abc123-def456.jsonl")
	content := `{"uuid":"1","sessionId":"abc123-def456","timestamp":"2024-01-15T10:00:00Z","message":{"role":"user","content":[{"type":"text","text":"Hello"}]}}`
	err = os.WriteFile(sessionFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create session file: %v", err)
	}

	w, err := NewFSWatcher(FSWatcherConfig{
		ProjectsDir: tmpDir,
		MaxAge:      24 * time.Hour,
	})
	if err != nil {
		t.Fatalf("NewFSWatcher() error = %v", err)
	}

	sessions, err := w.Discover()
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}

	if len(sessions) != 1 {
		t.Fatalf("Discover() returned %d sessions, want 1", len(sessions))
	}

	session := sessions[0]
	if session.ID != "abc123-def456" {
		t.Errorf("Session ID = %v, want abc123-def456", session.ID)
	}
	if session.EncodedPath != "-Users-Test-Projects-myapp" {
		t.Errorf("Session EncodedPath = %v, want -Users-Test-Projects-myapp", session.EncodedPath)
	}
}

func TestFSWatcher_Discover_FiltersOldSessions(t *testing.T) {
	tmpDir := t.TempDir()

	// Create project directory
	projectDir := filepath.Join(tmpDir, "-Users-Test-Projects-myapp")
	err := os.MkdirAll(projectDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create project dir: %v", err)
	}

	// Create a session file
	sessionFile := filepath.Join(projectDir, "old-session.jsonl")
	content := `{"uuid":"1","sessionId":"old","timestamp":"2024-01-15T10:00:00Z"}`
	err = os.WriteFile(sessionFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create session file: %v", err)
	}

	// Set modification time to 48 hours ago
	oldTime := time.Now().Add(-48 * time.Hour)
	err = os.Chtimes(sessionFile, oldTime, oldTime)
	if err != nil {
		t.Fatalf("Failed to set file time: %v", err)
	}

	// Create watcher with 24h max age
	w, err := NewFSWatcher(FSWatcherConfig{
		ProjectsDir: tmpDir,
		MaxAge:      24 * time.Hour,
	})
	if err != nil {
		t.Fatalf("NewFSWatcher() error = %v", err)
	}

	sessions, err := w.Discover()
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}

	// Should not include the old session
	if len(sessions) != 0 {
		t.Errorf("Discover() with 24h maxAge included %d old sessions, want 0", len(sessions))
	}
}

func TestFSWatcher_Discover_IgnoresNonJSONL(t *testing.T) {
	tmpDir := t.TempDir()

	// Create project directory
	projectDir := filepath.Join(tmpDir, "-Users-Test-Projects-myapp")
	err := os.MkdirAll(projectDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create project dir: %v", err)
	}

	// Create non-jsonl files
	files := []string{"readme.md", "config.json", "data.txt", "notes"}
	for _, f := range files {
		path := filepath.Join(projectDir, f)
		err = os.WriteFile(path, []byte("content"), 0644)
		if err != nil {
			t.Fatalf("Failed to create file %s: %v", f, err)
		}
	}

	w, err := NewFSWatcher(FSWatcherConfig{
		ProjectsDir: tmpDir,
	})
	if err != nil {
		t.Fatalf("NewFSWatcher() error = %v", err)
	}

	sessions, err := w.Discover()
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}

	if len(sessions) != 0 {
		t.Errorf("Discover() found %d sessions from non-jsonl files, want 0", len(sessions))
	}
}

func TestFSWatcher_DiscoverWithConfig(t *testing.T) {
	tmpDir := t.TempDir()

	// Create project directory
	projectDir := filepath.Join(tmpDir, "-Users-Test-Projects-myapp")
	err := os.MkdirAll(projectDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create project dir: %v", err)
	}

	// Create recent session
	recentFile := filepath.Join(projectDir, "recent-session.jsonl")
	err = os.WriteFile(recentFile, []byte(`{"uuid":"1"}`), 0644)
	if err != nil {
		t.Fatalf("Failed to create recent session: %v", err)
	}

	// Create old session
	oldFile := filepath.Join(projectDir, "old-session.jsonl")
	err = os.WriteFile(oldFile, []byte(`{"uuid":"2"}`), 0644)
	if err != nil {
		t.Fatalf("Failed to create old session: %v", err)
	}
	oldTime := time.Now().Add(-72 * time.Hour)
	os.Chtimes(oldFile, oldTime, oldTime)

	w, err := NewFSWatcher(FSWatcherConfig{
		ProjectsDir: tmpDir,
		MaxAge:      100 * time.Hour, // Large enough to include both
	})
	if err != nil {
		t.Fatalf("NewFSWatcher() error = %v", err)
	}

	// Test with custom max age that excludes old session
	sessions, err := w.DiscoverWithConfig(DiscoveryConfig{
		MaxAge: 48 * time.Hour,
	})
	if err != nil {
		t.Fatalf("DiscoverWithConfig() error = %v", err)
	}

	if len(sessions) != 1 {
		t.Errorf("DiscoverWithConfig() with 48h maxAge returned %d sessions, want 1", len(sessions))
	}
}

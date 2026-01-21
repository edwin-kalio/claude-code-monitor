# File Watcher Specification

## Overview

The watcher monitors `~/.claude/projects/` for new and modified JSONL files, tracks read positions for incremental parsing, and emits events when new activities are detected.

## Package Structure

```
internal/watcher/
├── watcher.go      # Watcher interface and types
├── fswatcher.go    # fsnotify implementation
├── tracker.go      # File position tracking
└── discovery.go    # Initial session discovery
```

---

## Watcher Interface

```go
// internal/watcher/watcher.go

package watcher

import (
    "context"

    "github.com/yourusername/ccm/internal/domain"
)

// Watcher monitors Claude Code session files
type Watcher interface {
    // Watch starts watching and returns a channel of events
    Watch(ctx context.Context) (<-chan Event, error)

    // Discover finds existing sessions without watching
    Discover() ([]domain.Session, error)

    // ReadHistoricalActivities loads all activities from a session file
    // Used when selecting a session to display historical logs
    ReadHistoricalActivities(jsonlPath string, limit int) ([]domain.Activity, error)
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
```

---

## FSNotify Watcher

```go
// internal/watcher/fswatcher.go

package watcher

import (
    "context"
    "os"
    "path/filepath"
    "sync"
    "time"

    "github.com/fsnotify/fsnotify"
    "github.com/rs/zerolog/log"

    "github.com/yourusername/ccm/internal/domain"
    "github.com/yourusername/ccm/internal/parser"
    "github.com/yourusername/ccm/pkg/claude"
)

// FSWatcher implements Watcher using fsnotify
type FSWatcher struct {
    projectsDir string
    parser      parser.Parser
    tracker     *Tracker
    debounce    time.Duration

    mu      sync.Mutex
    pending map[string]time.Time // Debounce tracking
}

// FSWatcherConfig configures the watcher
type FSWatcherConfig struct {
    ProjectsDir string        // Directory to watch (default: ~/.claude/projects)
    Debounce    time.Duration // Debounce duration (default: 100ms)
    MaxAge      time.Duration // Max age for session discovery (default: 24h)
}

// NewFSWatcher creates a new file system watcher
func NewFSWatcher(cfg FSWatcherConfig) (*FSWatcher, error) {
    if cfg.ProjectsDir == "" {
        cfg.ProjectsDir = claude.DefaultProjectsDir()
    }
    if cfg.Debounce == 0 {
        cfg.Debounce = 100 * time.Millisecond
    }

    return &FSWatcher{
        projectsDir: cfg.ProjectsDir,
        parser:      parser.NewJSONLParser(),
        tracker:     NewTracker(),
        debounce:    cfg.Debounce,
        pending:     make(map[string]time.Time),
    }, nil
}

// Watch starts watching for file changes
func (w *FSWatcher) Watch(ctx context.Context) (<-chan Event, error) {
    events := make(chan Event, 100)

    // Create fsnotify watcher
    fsWatcher, err := fsnotify.NewWatcher()
    if err != nil {
        return nil, fmt.Errorf("failed to create watcher: %w", err)
    }

    // Watch projects directory
    if err := w.watchRecursive(fsWatcher, w.projectsDir); err != nil {
        fsWatcher.Close()
        return nil, fmt.Errorf("failed to watch directory: %w", err)
    }

    // Start event processing goroutine
    go w.processEvents(ctx, fsWatcher, events)

    // Initial discovery
    go func() {
        sessions, err := w.Discover()
        if err != nil {
            events <- Event{Type: EventTypeError, Error: err}
            return
        }
        for _, session := range sessions {
            s := session // Copy for closure
            events <- Event{Type: EventTypeSessionNew, Session: &s}
        }
    }()

    return events, nil
}

// processEvents handles fsnotify events
func (w *FSWatcher) processEvents(ctx context.Context, fsWatcher *fsnotify.Watcher, events chan<- Event) {
    defer close(events)
    defer fsWatcher.Close()

    debounceTicker := time.NewTicker(50 * time.Millisecond)
    defer debounceTicker.Stop()

    for {
        select {
        case <-ctx.Done():
            return

        case fsEvent, ok := <-fsWatcher.Events:
            if !ok {
                return
            }
            w.handleFSEvent(fsEvent, events)

        case err, ok := <-fsWatcher.Errors:
            if !ok {
                return
            }
            events <- Event{Type: EventTypeError, Error: err}

        case <-debounceTicker.C:
            w.processPending(events)
        }
    }
}

// handleFSEvent processes a single fsnotify event
func (w *FSWatcher) handleFSEvent(fsEvent fsnotify.Event, events chan<- Event) {
    path := fsEvent.Name

    // Only care about .jsonl files
    if filepath.Ext(path) != ".jsonl" {
        // Check if it's a new directory to watch
        if fsEvent.Op&fsnotify.Create != 0 {
            if info, err := os.Stat(path); err == nil && info.IsDir() {
                // Add to watch list (new project directory)
                log.Debug().Str("path", path).Msg("Watching new project directory")
            }
        }
        return
    }

    switch {
    case fsEvent.Op&fsnotify.Create != 0:
        // New session file
        session, err := domain.NewSession(path)
        if err != nil {
            events <- Event{Type: EventTypeError, Error: err}
            return
        }
        events <- Event{Type: EventTypeSessionNew, Session: session}

    case fsEvent.Op&fsnotify.Write != 0:
        // Modified file - debounce
        w.mu.Lock()
        w.pending[path] = time.Now()
        w.mu.Unlock()

    case fsEvent.Op&fsnotify.Remove != 0:
        // Deleted session file
        sessionID := strings.TrimSuffix(filepath.Base(path), ".jsonl")
        events <- Event{
            Type:      EventTypeSessionDeleted,
            SessionID: sessionID,
        }
    }
}

// processPending handles debounced file modifications
func (w *FSWatcher) processPending(events chan<- Event) {
    w.mu.Lock()
    defer w.mu.Unlock()

    now := time.Now()
    for path, lastUpdate := range w.pending {
        if now.Sub(lastUpdate) < w.debounce {
            continue // Not ready yet
        }
        delete(w.pending, path)

        // Read new content
        activities, usage, err := w.readNewContent(path)
        if err != nil {
            events <- Event{Type: EventTypeError, Error: err}
            continue
        }

        sessionID := strings.TrimSuffix(filepath.Base(path), ".jsonl")
        for _, act := range activities {
            a := act // Copy
            events <- Event{
                Type:      EventTypeActivityNew,
                Activity:  &a,
                SessionID: sessionID,
                Usage:     &usage,
            }
        }
    }
}

// readNewContent reads only new content from a file
func (w *FSWatcher) readNewContent(path string) ([]domain.Activity, domain.TokenUsage, error) {
    file, err := os.Open(path)
    if err != nil {
        return nil, domain.TokenUsage{}, err
    }
    defer file.Close()

    // Get current position and seek to it
    pos := w.tracker.GetPosition(path)
    if _, err := file.Seek(pos, 0); err != nil {
        return nil, domain.TokenUsage{}, err
    }

    // Read new lines
    var activities []domain.Activity
    var totalUsage domain.TokenUsage

    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        line := scanner.Bytes()
        acts, usage, err := w.parser.ParseLine(line)
        if err != nil {
            log.Warn().Err(err).Str("path", path).Msg("Failed to parse line")
            continue
        }
        activities = append(activities, acts...)
        totalUsage.Add(usage)
    }

    // Update position
    newPos, _ := file.Seek(0, io.SeekCurrent)
    w.tracker.SetPosition(path, newPos)

    return activities, totalUsage, scanner.Err()
}

// watchRecursive adds a directory and its subdirectories to the watcher
func (w *FSWatcher) watchRecursive(watcher *fsnotify.Watcher, root string) error {
    return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }
        if info.IsDir() {
            return watcher.Add(path)
        }
        return nil
    })
}

// ReadHistoricalActivities reads all activities from a session file
// This is used to load historical logs when a session is selected
func (w *FSWatcher) ReadHistoricalActivities(jsonlPath string, limit int) ([]domain.Activity, error) {
    file, err := os.Open(jsonlPath)
    if err != nil {
        return nil, err
    }
    defer file.Close()

    var activities []domain.Activity

    scanner := bufio.NewScanner(file)
    scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024) // 1MB max line
    for scanner.Scan() {
        line := scanner.Bytes()
        acts, _, err := w.parser.ParseLine(line)
        if err != nil {
            continue // Skip unparseable lines
        }
        activities = append(activities, acts...)
    }

    // If we have more than limit, take the most recent ones
    if limit > 0 && len(activities) > limit {
        activities = activities[len(activities)-limit:]
    }

    return activities, scanner.Err()
}
```

---

## Position Tracker

```go
// internal/watcher/tracker.go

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
```

---

## Session Discovery

```go
// internal/watcher/discovery.go

package watcher

import (
    "os"
    "path/filepath"
    "sort"
    "time"

    "github.com/yourusername/ccm/internal/domain"
)

// DiscoveryConfig configures session discovery
type DiscoveryConfig struct {
    MaxAge time.Duration // Maximum age of sessions to include
}

// Discover finds existing sessions in the projects directory
func (w *FSWatcher) Discover() ([]domain.Session, error) {
    return w.DiscoverWithConfig(DiscoveryConfig{
        MaxAge: 24 * time.Hour,
    })
}

// DiscoverWithConfig finds sessions with custom configuration
func (w *FSWatcher) DiscoverWithConfig(cfg DiscoveryConfig) ([]domain.Session, error) {
    var sessions []domain.Session
    cutoff := time.Now().Add(-cfg.MaxAge)

    // Walk projects directory
    err := filepath.Walk(w.projectsDir, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return nil // Skip inaccessible files
        }

        // Only process .jsonl files
        if info.IsDir() || filepath.Ext(path) != ".jsonl" {
            return nil
        }

        // Check modification time
        if info.ModTime().Before(cutoff) {
            return nil // Too old
        }

        // Create session
        session, err := domain.NewSession(path)
        if err != nil {
            return nil // Skip invalid sessions
        }

        // Read first line for metadata
        if err := w.populateSessionMetadata(session, path); err != nil {
            // Non-fatal, use defaults
        }

        sessions = append(sessions, *session)
        return nil
    })

    if err != nil {
        return nil, fmt.Errorf("failed to discover sessions: %w", err)
    }

    // Sort by last activity (most recent first)
    sort.Slice(sessions, func(i, j int) bool {
        return sessions[i].LastActivity.After(sessions[j].LastActivity)
    })

    return sessions, nil
}

// populateSessionMetadata reads the file to extract metadata
func (w *FSWatcher) populateSessionMetadata(session *domain.Session, path string) error {
    file, err := os.Open(path)
    if err != nil {
        return err
    }
    defer file.Close()

    // Read first line for creation time
    scanner := bufio.NewScanner(file)
    if scanner.Scan() {
        var raw struct {
            Timestamp string  `json:"timestamp"`
            GitBranch *string `json:"gitBranch"`
        }
        if json.Unmarshal(scanner.Bytes(), &raw) == nil {
            if ts, err := time.Parse(time.RFC3339, raw.Timestamp); err == nil {
                session.CreatedAt = ts
            }
            if raw.GitBranch != nil {
                session.Branch = *raw.GitBranch
            }
        }
    }

    // Get file info for last modification time
    info, err := file.Stat()
    if err == nil {
        session.LastActivity = info.ModTime()
    }

    // Set initial file position to end (we'll read new content from here)
    endPos, _ := file.Seek(0, io.SeekEnd)
    w.tracker.SetPosition(path, endPos)

    return nil
}
```

---

## Watcher Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                        FSWatcher                                 │
│                                                                  │
│  ┌──────────────┐     ┌──────────────┐     ┌──────────────┐    │
│  │   fsnotify   │────▶│   debounce   │────▶│    parser    │    │
│  │   events     │     │    buffer    │     │              │    │
│  └──────────────┘     └──────────────┘     └──────────────┘    │
│         │                                          │            │
│         │ CREATE/DELETE                            │ activities │
│         ▼                                          ▼            │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │                     Event Channel                         │  │
│  │  SessionNew | SessionDeleted | ActivityNew | Error        │  │
│  └──────────────────────────────────────────────────────────┘  │
│                              │                                  │
│                              │                                  │
│  ┌──────────────┐            │                                  │
│  │   Tracker    │◀───────────┤                                  │
│  │  positions   │            │                                  │
│  └──────────────┘            │                                  │
│                              ▼                                  │
└─────────────────────────────────────────────────────────────────┘
                               │
                               │ Events
                               ▼
                        ┌─────────────┐
                        │    Store    │
                        └─────────────┘
```

---

## Usage Example

```go
func main() {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    watcher, err := NewFSWatcher(FSWatcherConfig{})
    if err != nil {
        log.Fatal().Err(err).Msg("Failed to create watcher")
    }

    events, err := watcher.Watch(ctx)
    if err != nil {
        log.Fatal().Err(err).Msg("Failed to start watching")
    }

    for event := range events {
        switch event.Type {
        case EventTypeSessionNew:
            fmt.Printf("New session: %s\n", event.Session.DisplayName)
        case EventTypeActivityNew:
            fmt.Printf("New activity: %s\n", event.Activity.Content)
        case EventTypeSessionDeleted:
            fmt.Printf("Session deleted: %s\n", event.SessionID)
        case EventTypeError:
            fmt.Printf("Error: %v\n", event.Error)
        }
    }
}
```

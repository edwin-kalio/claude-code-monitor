package watcher

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/rs/zerolog/log"

	"github.com/eduardolat/ccm/internal/domain"
	"github.com/eduardolat/ccm/internal/parser"
	"github.com/eduardolat/ccm/pkg/claude"
)

// FSWatcher implements Watcher using fsnotify
type FSWatcher struct {
	projectsDir string
	parser      parser.Parser
	tracker     *Tracker
	debounce    time.Duration
	maxAge      time.Duration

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
	if cfg.MaxAge == 0 {
		cfg.MaxAge = 24 * time.Hour
	}

	return &FSWatcher{
		projectsDir: cfg.ProjectsDir,
		parser:      parser.NewJSONLParser(),
		tracker:     NewTracker(),
		debounce:    cfg.Debounce,
		maxAge:      cfg.MaxAge,
		pending:     make(map[string]time.Time),
	}, nil
}

// Watch starts watching for file changes
func (w *FSWatcher) Watch(ctx context.Context) (<-chan Event, error) {
	events := make(chan Event, 100)

	// Check if projects directory exists
	if _, err := os.Stat(w.projectsDir); os.IsNotExist(err) {
		// Directory doesn't exist - return empty events channel
		go func() {
			<-ctx.Done()
			close(events)
		}()
		return events, nil
	}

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
			w.handleFSEvent(fsWatcher, fsEvent, events)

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
func (w *FSWatcher) handleFSEvent(fsWatcher *fsnotify.Watcher, fsEvent fsnotify.Event, events chan<- Event) {
	path := fsEvent.Name

	// Only care about .jsonl files
	if filepath.Ext(path) != ".jsonl" {
		// Check if it's a new directory to watch
		if fsEvent.Op&fsnotify.Create != 0 {
			if info, err := os.Stat(path); err == nil && info.IsDir() {
				// Add to watch list (new project directory)
				log.Debug().Str("path", path).Msg("Watching new project directory")
				_ = fsWatcher.Add(path)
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
		w.tracker.Remove(path)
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
			log.Warn().Err(err).Str("path", path).Msg("Failed to read new content")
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
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024) // 1MB max line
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

// watchRecursive adds a directory and its subdirectories to the watcher
func (w *FSWatcher) watchRecursive(watcher *fsnotify.Watcher, root string) error {
	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip inaccessible paths
		}
		if info.IsDir() {
			if err := watcher.Add(path); err != nil {
				log.Warn().Err(err).Str("path", path).Msg("Failed to watch directory")
			}
		}
		return nil
	})
}

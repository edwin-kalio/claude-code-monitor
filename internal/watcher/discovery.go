package watcher

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"

	jsoniter "github.com/json-iterator/go"
	"github.com/rs/zerolog/log"

	"github.com/eduardolat/ccm/internal/domain"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

// DiscoveryConfig configures session discovery
type DiscoveryConfig struct {
	MaxAge time.Duration // Maximum age of sessions to include
}

// Discover finds existing sessions in the projects directory
func (w *FSWatcher) Discover() ([]domain.Session, error) {
	sessions, err := w.DiscoverWithConfig(DiscoveryConfig{
		MaxAge: w.maxAge,
	})
	if err == nil {
		log.Debug().Int("count", len(sessions)).Str("dir", w.projectsDir).Msg("Discovered sessions")
	}
	return sessions, err
}

// DiscoverWithConfig finds sessions with custom configuration
func (w *FSWatcher) DiscoverWithConfig(cfg DiscoveryConfig) ([]domain.Session, error) {
	var sessions []domain.Session
	cutoff := time.Now().Add(-cfg.MaxAge)

	// Check if directory exists
	if _, err := os.Stat(w.projectsDir); os.IsNotExist(err) {
		return sessions, nil // Return empty list
	}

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
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024) // 1MB max line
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

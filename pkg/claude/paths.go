// Package claude provides utilities for working with Claude Code files and paths
package claude

import (
	"os"
	"path/filepath"
	"strings"
)

// DefaultProjectsDir returns the Claude projects directory
func DefaultProjectsDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claude", "projects")
}

// EncodePath converts a filesystem path to Claude's encoded format
// /Users/Edwin/Projects/kalio -> -Users-Edwin-Projects-kalio
func EncodePath(path string) string {
	return strings.ReplaceAll(path, "/", "-")
}

// DecodePath converts Claude's encoded path back to filesystem path
// -Users-Edwin-Projects-kalio -> /Users/Edwin/Projects/kalio
func DecodePath(encoded string) string {
	if !strings.HasPrefix(encoded, "-") {
		return encoded
	}
	return "/" + strings.ReplaceAll(encoded[1:], "-", "/")
}

// GenerateDisplayName creates a short display name from a project path
// /Users/Edwin/Projects/kalio/platform -> kalio/platform
func GenerateDisplayName(projectPath string) string {
	parts := strings.Split(projectPath, "/")

	// Find "Projects" marker and take subsequent parts
	for i, part := range parts {
		if part == "Projects" && i+1 < len(parts) {
			remaining := parts[i+1:]
			if len(remaining) > 2 {
				remaining = remaining[:2]
			}
			return strings.Join(remaining, "/")
		}
	}

	// Fallback: last two parts
	if len(parts) >= 2 {
		return strings.Join(parts[len(parts)-2:], "/")
	}
	return filepath.Base(projectPath)
}

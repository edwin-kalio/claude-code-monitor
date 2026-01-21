// Package config handles application configuration
package config

import (
	"os"
	"path/filepath"

	"github.com/eduardolat/ccm/pkg/claude"
)

// Config holds the application configuration
type Config struct {
	// Paths
	ProjectsDir string // Directory to watch for sessions
	ConfigFile  string // Config file path

	// Display
	Theme    string // Color theme (dark/light)
	MaxItems int    // Maximum activities to keep per session

	// Filters
	SessionID   string // Focus on specific session
	ProjectPath string // Filter to specific project

	// Behavior
	DebugMode bool // Enable debug output
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	home, _ := os.UserHomeDir()
	return &Config{
		ProjectsDir: claude.DefaultProjectsDir(),
		ConfigFile:  filepath.Join(home, ".config", "ccm", "config.toml"),
		Theme:       "dark",
		MaxItems:    1000,
		DebugMode:   false,
	}
}

// Load loads configuration from file and environment
func Load() (*Config, error) {
	cfg := DefaultConfig()

	// Check for CCM_DEBUG environment variable
	if os.Getenv("CCM_DEBUG") != "" {
		cfg.DebugMode = true
	}

	// Check for custom projects directory
	if dir := os.Getenv("CCM_PROJECTS_DIR"); dir != "" {
		cfg.ProjectsDir = dir
	}

	return cfg, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	// Check if projects directory exists
	if _, err := os.Stat(c.ProjectsDir); os.IsNotExist(err) {
		// Directory doesn't exist yet - this is OK, Claude Code may not have been used
		return nil
	}
	return nil
}

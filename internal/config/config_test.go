package config

import (
	"os"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg == nil {
		t.Fatal("DefaultConfig() returned nil")
	}

	if cfg.Theme != "dark" {
		t.Errorf("Default Theme = %v, want dark", cfg.Theme)
	}

	if cfg.MaxItems != 1000 {
		t.Errorf("Default MaxItems = %d, want 1000", cfg.MaxItems)
	}

	if cfg.DebugMode != false {
		t.Error("Default DebugMode should be false")
	}

	// ProjectsDir should be set
	if cfg.ProjectsDir == "" {
		t.Error("Default ProjectsDir should not be empty")
	}
}

func TestLoad(t *testing.T) {
	// Save original env vars
	origDebug := os.Getenv("CCM_DEBUG")
	origProjectsDir := os.Getenv("CCM_PROJECTS_DIR")
	defer func() {
		os.Setenv("CCM_DEBUG", origDebug)
		os.Setenv("CCM_PROJECTS_DIR", origProjectsDir)
	}()

	t.Run("default load", func(t *testing.T) {
		os.Unsetenv("CCM_DEBUG")
		os.Unsetenv("CCM_PROJECTS_DIR")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if cfg.DebugMode {
			t.Error("DebugMode should be false without CCM_DEBUG")
		}
	})

	t.Run("CCM_DEBUG environment variable", func(t *testing.T) {
		os.Setenv("CCM_DEBUG", "1")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if !cfg.DebugMode {
			t.Error("DebugMode should be true with CCM_DEBUG=1")
		}

		os.Unsetenv("CCM_DEBUG")
	})

	t.Run("CCM_PROJECTS_DIR environment variable", func(t *testing.T) {
		customDir := "/custom/projects/dir"
		os.Setenv("CCM_PROJECTS_DIR", customDir)

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if cfg.ProjectsDir != customDir {
			t.Errorf("ProjectsDir = %v, want %v", cfg.ProjectsDir, customDir)
		}

		os.Unsetenv("CCM_PROJECTS_DIR")
	})
}

func TestConfig_Validate(t *testing.T) {
	t.Run("valid config with non-existent dir", func(t *testing.T) {
		cfg := &Config{
			ProjectsDir: "/non/existent/path",
		}
		err := cfg.Validate()
		// Non-existent dir is OK (Claude Code may not have been used yet)
		if err != nil {
			t.Errorf("Validate() error = %v, should be nil for non-existent dir", err)
		}
	})

	t.Run("valid config with existing dir", func(t *testing.T) {
		tmpDir := t.TempDir()
		cfg := &Config{
			ProjectsDir: tmpDir,
		}
		err := cfg.Validate()
		if err != nil {
			t.Errorf("Validate() error = %v", err)
		}
	})
}

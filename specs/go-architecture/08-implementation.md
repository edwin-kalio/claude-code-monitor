# Implementation Phases

## Overview

The implementation is divided into 5 phases. Each phase produces a working (if limited) binary that can be tested.

---

## Phase 1: Core Infrastructure

**Goal:** Project setup, domain models, parser, and basic CLI.

### Tasks

```
[ ] Project Setup
    [ ] Initialize Go module
    [ ] Create directory structure
    [ ] Add dependencies to go.mod
    [ ] Create Makefile
    [ ] Set up .gitignore

[ ] Domain Models (internal/domain/)
    [ ] Implement Session struct
    [ ] Implement Activity struct
    [ ] Implement TokenUsage struct
    [ ] Implement types and enums
    [ ] Implement path utilities (pkg/claude/)
    [ ] Write unit tests

[ ] Parser (internal/parser/)
    [ ] Implement RawLine JSON structs
    [ ] Implement JSONLParser.ParseLine()
    [ ] Implement content extraction
    [ ] Implement tool-specific parsing
    [ ] Implement GenerateSummary()
    [ ] Write parser tests with real JSONL samples

[ ] Basic CLI
    [ ] Set up cobra root command
    [ ] Implement --version flag
    [ ] Add test command that parses a file and dumps output
```

### Verification

```bash
# Build
make build

# Test parser with real session file
./bin/ccm parse ~/.claude/projects/-Users-.../abc123.jsonl

# Run tests
make test
```

### Deliverables

- `ccm` binary that can parse JSONL files
- 80%+ test coverage for parser

---

## Phase 2: Watcher Service

**Goal:** File system watching with incremental reading.

### Tasks

```
[ ] Tracker (internal/watcher/tracker.go)
    [ ] Implement position storage
    [ ] Implement GetPosition/SetPosition
    [ ] Write tests

[ ] Discovery (internal/watcher/discovery.go)
    [ ] Implement session discovery
    [ ] Implement metadata extraction
    [ ] Filter by age
    [ ] Write tests

[ ] Watcher (internal/watcher/fswatcher.go)
    [ ] Set up fsnotify watcher
    [ ] Implement recursive directory watching
    [ ] Implement event debouncing
    [ ] Implement incremental file reading
    [ ] Bridge events to channel
    [ ] Handle errors gracefully
    [ ] Write integration tests

[ ] CLI Enhancement
    [ ] Add watch command for testing
    [ ] Print events to stdout
```

### Verification

```bash
# Start watcher and observe output
./bin/ccm watch

# In another terminal, start Claude Code
claude

# Verify events appear in watcher output
```

### Deliverables

- Working file watcher
- Automatic session discovery
- Incremental parsing of new content

---

## Phase 3: Basic TUI

**Goal:** Minimal Bubbletea application with static data.

### Tasks

```
[ ] Styles (internal/ui/styles/)
    [ ] Implement color palette
    [ ] Implement base styles
    [ ] Implement tool tag styles

[ ] Header Component
    [ ] Implement Model
    [ ] Implement View
    [ ] Add clock tick

[ ] Session List Component
    [ ] Implement Model with bubbles/list
    [ ] Implement item delegate
    [ ] Implement keyboard navigation
    [ ] Implement selection events

[ ] Log Stream Component
    [ ] Implement Model with bubbles/viewport
    [ ] Implement activity rendering
    [ ] Implement scrolling
    [ ] Basic tool tag coloring

[ ] Main App
    [ ] Implement Model with sub-components
    [ ] Implement layout (split pane)
    [ ] Implement window resize handling
    [ ] Wire up keyboard handlers
    [ ] Implement quit

[ ] Entry Point
    [ ] Create main.go
    [ ] Initialize program with alt screen
    [ ] Load test data
```

### Verification

```bash
# Run with mock data
./bin/ccm --test-mode

# Manual testing:
# - Sessions visible
# - Tab switches sessions
# - Arrow keys scroll
# - q quits
```

### Deliverables

- Basic TUI with split pane layout
- Session list and log stream display
- Keyboard navigation working

---

## Phase 4: Real-Time Integration

**Goal:** Connect watcher to UI with live updates.

### Tasks

```
[ ] Store (internal/store/)
    [ ] Implement MemoryStore
    [ ] Implement event handling
    [ ] Implement subscriptions
    [ ] Implement query helpers
    [ ] Write tests

[ ] App Integration
    [ ] Wire watcher to store
    [ ] Wire store events to Bubbletea messages
    [ ] Implement listenForStoreEvents command
    [ ] Update UI on new sessions
    [ ] Update UI on new activities

[ ] Log Stream Enhancements
    [ ] Implement auto-scroll
    [ ] Implement scroll pause
    [ ] Add new entry highlighting
    [ ] Show session info

[ ] Session List Enhancements
    [ ] Show real token usage
    [ ] Show real tool counts
    [ ] Show activity status colors
    [ ] Auto-select first session

[ ] Activity Bar
    [ ] Implement current message display
    [ ] Implement todo progress (if available)

[ ] Performance
    [ ] Implement activity ring buffer
    [ ] Debounce rapid updates
    [ ] Optimize rendering
```

### Verification

```bash
# Terminal 1: Start monitor
./bin/ccm

# Terminal 2: Start Claude Code
cd ~/Projects/some-project
claude

# Perform actions in Claude Code
# Verify they appear in monitor in real-time
```

### Deliverables

- Real-time activity monitoring
- Token and tool usage tracking
- Auto-scrolling with pause on scroll up

---

## Phase 5: Polish & Distribution

**Goal:** Full features and release packaging.

### Tasks

```
[ ] Entry Expansion
    [ ] Implement toggle with Enter
    [ ] Render expanded details
    [ ] Show diff for Edit
    [ ] Show command output for Bash

[ ] Search/Filter
    [ ] Implement SearchBar component
    [ ] Implement filter logic
    [ ] Filter activities by text
    [ ] Filter sessions by text

[ ] Help Overlay
    [ ] Implement HelpOverlay component
    [ ] Show all shortcuts
    [ ] Toggle with ?

[ ] Display Modes
    [ ] Implement fullscreen mode (f)
    [ ] Implement compact mode

[ ] Configuration
    [ ] Implement config file loading (~/.config/ccm/config.toml)
    [ ] Implement theme selection
    [ ] Implement CLI flags
        [ ] --session
        [ ] --project
        [ ] --theme

[ ] Error Handling
    [ ] Graceful handling of missing ~/.claude
    [ ] Show setup instructions
    [ ] Handle permission errors
    [ ] Handle corrupted files

[ ] Distribution
    [ ] Set up goreleaser
    [ ] Create GitHub Actions workflow
    [ ] Build for darwin/amd64, darwin/arm64, linux/amd64
    [ ] Create Homebrew formula
    [ ] Write README with screenshots
    [ ] Create CHANGELOG

[ ] Testing
    [ ] Add integration tests
    [ ] Test on macOS (Intel + ARM)
    [ ] Test on Linux
    [ ] Test with various terminal emulators
```

### Verification

```bash
# Install from release
brew install ccm

# Or download binary
curl -L https://github.com/user/ccm/releases/download/v0.1.0/ccm_darwin_arm64 -o ccm
chmod +x ccm

# Test all features
./ccm --version
./ccm --theme light
./ccm --session abc123
./ccm --project ~/Projects/myproject
```

### Deliverables

- Full-featured TUI application
- Installable via Homebrew
- Downloadable binary releases
- Documentation

---

## Dependency Graph

```
Phase 1 (Core)
    │
    ├── Domain models
    │       │
    │       └── Parser ────────────────┐
    │                                  │
    ▼                                  │
Phase 2 (Watcher)                      │
    │                                  │
    ├── Tracker                        │
    │       │                          │
    │       └── FSWatcher ─────────────┤
    │               │                  │
    ▼               │                  │
Phase 3 (Basic TUI) │                  │
    │               │                  │
    ├── Styles      │                  │
    │       │       │                  │
    │       └── Components             │
    │               │                  │
    ▼               ▼                  │
Phase 4 (Real-time)                    │
    │                                  │
    ├── Store ◀────────────────────────┘
    │       │
    │       └── Live Updates
    │
    ▼
Phase 5 (Polish)
    │
    └── Full Features + Distribution
```

---

## Getting Started Commands

```bash
# Phase 1: Initialize project
mkdir -p cmd/ccm internal/{app,config,domain,parser,watcher,store} internal/ui/{components,styles} pkg/claude
go mod init github.com/yourusername/ccm

# Add dependencies
go get github.com/charmbracelet/bubbletea
go get github.com/charmbracelet/bubbles
go get github.com/charmbracelet/lipgloss
go get github.com/fsnotify/fsnotify
go get github.com/json-iterator/go
go get github.com/spf13/cobra
go get github.com/spf13/viper
go get github.com/rs/zerolog
go get github.com/stretchr/testify

# Verify
go mod tidy
go build ./...
```

---

## Success Criteria

### MVP (Phase 4 Complete)

- [ ] Displays all active Claude Code sessions
- [ ] Shows real-time activity as it happens
- [ ] Basic navigation and scrolling
- [ ] Token and tool usage displayed
- [ ] Usable for monitoring multiple agents

### Full Release (Phase 5 Complete)

- [ ] Installable via Homebrew or binary download
- [ ] Search and filter working
- [ ] Entry expansion working
- [ ] Help overlay working
- [ ] Configuration file supported
- [ ] Documented with README
- [ ] Cross-platform builds

---

## Risk Mitigation

| Risk | Mitigation |
|------|------------|
| Bubbletea learning curve | Start with simple components, use bubbles library |
| fsnotify cross-platform issues | Test early on both macOS and Linux |
| Large JSONL files | Stream parsing, ring buffer for activities |
| JSONL format changes | Defensive parsing, skip unknown fields |
| Terminal compatibility | Test on iTerm2, Terminal.app, Alacritty |

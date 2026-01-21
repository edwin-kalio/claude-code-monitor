# Claude Code Monitor - Go Architecture

## Overview

This document describes the Go implementation architecture for `ccm`, a terminal UI for monitoring Claude Code sessions in real-time.

## Tech Stack

| Component | Technology | Rationale |
|-----------|------------|-----------|
| **Language** | Go 1.22+ | Single binary, excellent concurrency |
| **TUI Framework** | Bubbletea | Elm-architecture, composable, well-maintained |
| **TUI Styling** | Lipgloss | Declarative styling, consistent with Bubbletea |
| **TUI Components** | Bubbles | Pre-built components (list, viewport, textinput) |
| **File Watching** | fsnotify | Native, efficient, cross-platform |
| **JSON Parsing** | encoding/json + jsoniter | Fast, streaming capable |
| **CLI** | cobra | Industry standard, feature-rich |
| **Config** | viper | Flexible config loading |
| **Logging** | zerolog | Structured, zero-allocation |

## Design Principles

1. **Event-Driven Architecture** - Components communicate through typed events
2. **Separation of Concerns** - Clear boundaries between parsing, watching, state, UI
3. **Testability** - Interfaces for all services, easy mocking
4. **Resource Efficiency** - Stream processing, minimal allocations
5. **Graceful Degradation** - Handle errors without crashing

## Project Structure

```
claude-code-monitor/
├── cmd/
│   └── ccm/
│       └── main.go                 # Entry point, DI wiring
├── internal/
│   ├── app/
│   │   ├── app.go                  # Main Bubbletea model
│   │   ├── commands.go             # Bubbletea commands (includes process scanning)
│   │   ├── messages.go             # All message types
│   │   ├── update.go               # Update logic
│   │   └── view.go                 # View rendering
│   ├── config/
│   │   ├── config.go               # Configuration struct
│   │   └── loader.go               # Load from file/env
│   ├── domain/
│   │   ├── session.go              # Session entity
│   │   ├── activity.go             # Activity entity
│   │   ├── token.go                # Token usage
│   │   └── types.go                # Enums, constants
│   ├── parser/
│   │   ├── parser.go               # JSONL parser interface
│   │   ├── jsonl.go                # Line-by-line parsing (polymorphic content)
│   │   ├── content.go              # Content block extraction
│   │   ├── tools.go                # Tool-specific parsing
│   │   └── path.go                 # Path encoding/decoding
│   ├── process/                    # NEW: Process scanning
│   │   └── scanner.go              # Scans for running Claude agents
│   ├── watcher/
│   │   ├── watcher.go              # Watcher interface
│   │   ├── fswatcher.go            # fsnotify implementation
│   │   ├── tracker.go              # File position tracking
│   │   └── discovery.go            # Session discovery
│   ├── store/
│   │   ├── store.go                # State store interface
│   │   ├── memory.go               # In-memory implementation
│   │   └── events.go               # Store events
│   └── ui/
│       ├── components/
│       │   ├── header/
│       │   │   └── header.go       # Header with ASCII logo
│       │   ├── processlist/        # NEW: Replaces sessionlist
│       │   │   └── processlist.go  # Running agents list
│       │   ├── logstream/
│       │   │   └── logstream.go    # Activity log stream
│       │   ├── activitybar/
│       │   │   └── activitybar.go  # Current activity display
│       │   └── help/
│       │       └── help.go         # Help overlay
│       ├── keys/
│       │   └── keys.go             # Key bindings
│       └── styles/
│           ├── styles.go           # Style definitions
│           └── theme.go            # Theme support
├── pkg/
│   └── claude/
│       └── paths.go                # Claude-specific path utilities
├── go.mod
├── go.sum
├── Makefile
├── .goreleaser.yaml                # Release automation
└── README.md
```

## Data Flow

The application has two parallel data flows: process scanning and file watching.

```
┌─────────────────────────────────────────────────────────────────────────┐
│                         Process Scanner                                  │
│                  (scans running claude processes)                        │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐              │
│  │  ps command  │───▶│  lsof (cwd)  │───▶│   Process    │              │
│  │              │    │              │    │  structs     │              │
│  └──────────────┘    └──────────────┘    └──────────────┘              │
└─────────────────────────────────────────────────────────────────────────┘
                                    │ every 2 seconds
                                    │ ProcessesMsg
                                    ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                          Bubbletea App                                   │
│  ┌──────────────────────────────────────────────────────────────────┐  │
│  │                           Model                                   │  │
│  │  ┌─────────┐ ┌─────────────┐ ┌───────────┐ ┌─────────────┐      │  │
│  │  │ Header  │ │ ProcessList │ │ LogStream │ │ ActivityBar │      │  │
│  │  │ (logo)  │ │ (agents)    │ │           │ │             │      │  │
│  │  └─────────┘ └─────────────┘ └───────────┘ └─────────────┘      │  │
│  └──────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────────┘
          │                              ▲
          │ Process selected             │
          │ (match WorkingDir to         │
          │  session's EncodedPath)      │
          ▼                              │
┌─────────────────────────────────────────────────────────────────────────┐
│                              Store                                       │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐              │
│  │   Sessions   │    │  Activities  │    │   Events     │              │
│  │   (map)      │    │   (buffer)   │    │  (channel)   │              │
│  └──────────────┘    └──────────────┘    └──────────────┘              │
└─────────────────────────────────────────────────────────────────────────┘
          ▲                              │
          │ domain.Activity              │ Historical activities
          │                              │ (load from JSONL)
┌─────────────────────────────────────────────────────────────────────────┐
│                              Watcher                                     │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐              │
│  │  FSWatcher   │───▶│   Tracker    │───▶│   Parser     │              │
│  │              │    │ (positions)  │    │  (JSONL)     │              │
│  └──────────────┘    └──────────────┘    └──────────────┘              │
└─────────────────────────────────────────────────────────────────────────┘
                                    ▲
                                    │ fsnotify events
┌─────────────────────────────────────────────────────────────────────────┐
│                              File System                                 │
│                     ~/.claude/projects/**/*.jsonl                        │
└─────────────────────────────────────────────────────────────────────────┘

                                    │
                                    │ View()
                                    ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                              Terminal                                    │
└─────────────────────────────────────────────────────────────────────────┘
```

### Process ↔ Session Matching

When a process is selected in the UI:
1. The process's `WorkingDir` is encoded using `claude.EncodePath()`
2. Sessions are searched for a matching or prefix-matching `EncodedPath`
3. Historical activities are loaded from the session's JSONL file

## Document Index

| Document | Description |
|----------|-------------|
| `01-domain-models.md` | Domain entities and value objects |
| `02-parser.md` | JSONL parsing and content extraction |
| `03-watcher.md` | File system watching and tracking |
| `04-store.md` | State management and events |
| `05-ui-architecture.md` | Bubbletea model and components |
| `06-ui-components.md` | Individual component specs |
| `07-styles.md` | Lipgloss styling and themes |
| `08-cli.md` | Command-line interface |
| `09-implementation.md` | Phased implementation plan |

## Dependencies

```go
// go.mod
module github.com/yourusername/ccm

go 1.22

require (
    github.com/charmbracelet/bubbletea v0.25.0
    github.com/charmbracelet/bubbles v0.18.0
    github.com/charmbracelet/lipgloss v0.9.1
    github.com/fsnotify/fsnotify v1.7.0
    github.com/json-iterator/go v1.1.12
    github.com/spf13/cobra v1.8.0
    github.com/spf13/viper v1.18.0
    github.com/rs/zerolog v1.32.0
)
```

## Build & Distribution

```makefile
# Makefile
.PHONY: build install release

build:
	go build -o bin/ccm ./cmd/ccm

install:
	go install ./cmd/ccm

release:
	goreleaser release --clean

# Cross-compilation targets
build-all:
	GOOS=darwin GOARCH=amd64 go build -o bin/ccm-darwin-amd64 ./cmd/ccm
	GOOS=darwin GOARCH=arm64 go build -o bin/ccm-darwin-arm64 ./cmd/ccm
	GOOS=linux GOARCH=amd64 go build -o bin/ccm-linux-amd64 ./cmd/ccm
```

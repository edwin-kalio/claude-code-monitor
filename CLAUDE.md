# Claude Code Monitor (ccm)

A terminal UI for monitoring multiple Claude Code sessions in real-time. Think `htop` meets Claude Code.

## Quick Reference

```bash
# Development
go build -o bin/ccm ./cmd/ccm    # Build
go test ./...                     # Run all tests
go run ./cmd/ccm                  # Run directly

# With Make
make build                        # Build binary
make test                         # Run tests
make lint                         # Run linter
make run                          # Build and run
```

## Tech Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.22+ |
| TUI Framework | Bubbletea (Elm architecture) |
| TUI Styling | Lipgloss |
| TUI Components | Bubbles (list, viewport, textinput) |
| File Watching | fsnotify |
| JSON Parsing | jsoniter |
| CLI | cobra |
| Config | viper |
| Logging | zerolog |

## Project Structure

```
cmd/ccm/                    # Entry point
internal/
├── app/                    # Main Bubbletea application
│   ├── app.go             # Model definition
│   ├── update.go          # Update logic
│   ├── view.go            # View rendering
│   ├── commands.go        # Bubbletea commands
│   └── messages.go        # Message types
├── config/                 # Configuration loading
├── domain/                 # Domain models (Session, Activity, TokenUsage)
├── parser/                 # JSONL parsing
├── watcher/                # File system watching
├── store/                  # State management
└── ui/
    ├── components/         # UI components (header, sessionlist, logstream, etc.)
    └── styles/             # Lipgloss styles and themes
pkg/claude/                 # Claude-specific utilities (path encoding)
```

## Architecture Patterns

### Bubbletea Elm Architecture

All UI follows Model → Update → View:

```go
type Model struct {
    // State
}

func (m Model) Init() tea.Cmd { ... }
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) { ... }
func (m Model) View() string { ... }
```

### Event Flow

```
File System → Watcher → Store → Bubbletea Messages → UI Components
```

### Component Communication

- Components communicate through the parent model via messages
- Never directly call methods on sibling components
- Use `tea.Cmd` for async operations

## Code Conventions

### Naming

- Use descriptive names: `SessionList` not `SL`
- Messages end with `Msg`: `SelectionMsg`, `TickMsg`
- Commands are functions returning `tea.Cmd`

### Error Handling

- Return errors, don't panic
- Log warnings for recoverable errors (malformed JSONL lines)
- Show user-friendly messages in UI for fatal errors

### Styles

- All styles defined in `internal/ui/styles/styles.go`
- Use the color palette from `colors.go`
- Never hardcode colors in components

## Testing

```bash
# Run all tests
go test ./...

# Run specific package tests
go test ./internal/parser/...

# Run with coverage
go test -cover ./...

# Run with verbose output
go test -v ./internal/parser/...
```

### Test Files

- Parser tests use real JSONL samples from `testdata/`
- Watcher tests use temporary directories
- UI components can be tested with `teatest`

## Data Sources

Claude Code stores session data in:
```
~/.claude/projects/{encoded-path}/{session-uuid}.jsonl
```

Path encoding: `/Users/Edwin/Projects/kalio` → `-Users-Edwin-Projects-kalio`

## Key Files

| File | Purpose |
|------|---------|
| `internal/domain/session.go` | Session entity with status, tokens, tools |
| `internal/domain/activity.go` | Activity entity with tool details |
| `internal/parser/jsonl.go` | JSONL line parsing |
| `internal/watcher/fswatcher.go` | fsnotify-based file watcher |
| `internal/store/memory.go` | In-memory state store |
| `internal/app/app.go` | Main Bubbletea model |
| `internal/ui/styles/styles.go` | All Lipgloss styles |

## Specs

Detailed specifications are in `specs/go-architecture/`:

- `00-overview.md` - Architecture overview
- `01-domain-models.md` - Data models
- `02-parser.md` - JSONL parsing
- `03-watcher.md` - File watching
- `04-store.md` - State management
- `05-ui-architecture.md` - Bubbletea app structure
- `06-ui-components.md` - Component specs
- `07-styles.md` - Styling guide
- `08-implementation.md` - Implementation phases

## Common Tasks

### Adding a New Tool Type

1. Add to `KnownTools` in `internal/domain/types.go`
2. Add extraction logic in `internal/parser/tools.go`
3. Add summary format in `internal/domain/activity.go`
4. Add color/style in `internal/ui/styles/styles.go`

### Adding a New UI Component

1. Create directory in `internal/ui/components/{name}/`
2. Implement Model with Init, Update, View
3. Add to parent model in `internal/app/app.go`
4. Wire up in Update and View

### Adding a New Config Option

1. Add field to config struct in `internal/config/config.go`
2. Add flag in `cmd/ccm/main.go`
3. Add to config file loading in `internal/config/loader.go`

## Debugging

```bash
# Enable debug logging
CCM_DEBUG=1 ./bin/ccm

# Dump parsed activities
./bin/ccm parse ~/.claude/projects/-Users-.../session.jsonl

# Watch mode (prints events to stdout)
./bin/ccm watch --debug
```

## Dependencies

Key dependencies and their purposes:

```go
github.com/charmbracelet/bubbletea   // TUI framework
github.com/charmbracelet/bubbles     // Pre-built components
github.com/charmbracelet/lipgloss    // Styling
github.com/fsnotify/fsnotify         // File watching
github.com/json-iterator/go          // Fast JSON
github.com/spf13/cobra               // CLI framework
github.com/spf13/viper               // Configuration
github.com/rs/zerolog                // Structured logging
```

## Build & Release

```bash
# Local build
make build

# Cross-compile
make build-all

# Release (requires goreleaser)
make release
```

Binaries go to `bin/`. Releases are managed with goreleaser.

# Claude Code Monitor (ccm)

A terminal UI for monitoring multiple Claude Code sessions in real-time. Think `htop` meets Claude Code.

## Features

- Real-time monitoring of all active Claude Code sessions
- Session activity status indicators (active, idle, stale)
- Token usage tracking (input, output, cache)
- Tool usage counts and categorization
- Activity log streaming with expandable details
- Keyboard navigation and session switching
- Dark/light theme support
- Search and filtering

## Installation

### From Source

```bash
git clone https://github.com/eduardolat/ccm.git
cd ccm
make build
./bin/ccm
```

### Using Go

```bash
go install github.com/eduardolat/ccm/cmd/ccm@latest
```

## Usage

```bash
# Start monitoring all sessions
ccm

# Focus on a specific session
ccm --session <session-id>

# Filter to a specific project
ccm --project ~/Projects/myapp

# Use light theme
ccm --theme light

# Enable debug mode
CCM_DEBUG=1 ccm
```

## Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `q` / `Ctrl+C` | Quit |
| `Tab` | Switch focus between session list and log stream |
| `Shift+Tab` | Switch focus backwards |
| `j` / `Down` | Move down in list |
| `k` / `Up` | Move up in list |
| `Enter` | Select session / Expand activity |
| `/` | Toggle search mode |
| `f` | Toggle fullscreen mode |
| `?` | Show help overlay |
| `Esc` | Close overlay / Cancel |

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `CCM_DEBUG` | Enable debug output | `false` |
| `CCM_PROJECTS_DIR` | Claude projects directory | `~/.claude/projects` |

### CLI Flags

| Flag | Description |
|------|-------------|
| `--session` | Focus on specific session ID |
| `--project` | Filter to specific project path |
| `--theme` | Color theme (`dark` or `light`) |
| `--debug` | Enable debug mode |

## Data Source

CCM monitors Claude Code session files located at:
```
~/.claude/projects/{encoded-path}/{session-uuid}.jsonl
```

Where `encoded-path` is the project path with slashes replaced by dashes:
- `/Users/Edwin/Projects/kalio` becomes `-Users-Edwin-Projects-kalio`

## Architecture

```
cmd/ccm/                    # Entry point
internal/
├── app/                    # Main Bubbletea application
├── config/                 # Configuration loading
├── domain/                 # Domain models (Session, Activity, TokenUsage)
├── parser/                 # JSONL parsing
├── watcher/                # File system watching
├── store/                  # State management
└── ui/
    ├── components/         # UI components (header, sessionlist, logstream, etc.)
    └── styles/             # Lipgloss styles and themes
pkg/claude/                 # Claude-specific utilities
```

## Development

```bash
# Build
make build

# Run tests
make test

# Run with coverage
go test -cover ./...

# Lint
make lint

# Run directly
go run ./cmd/ccm
```

## Tech Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.22+ |
| TUI Framework | [Bubbletea](https://github.com/charmbracelet/bubbletea) |
| TUI Styling | [Lipgloss](https://github.com/charmbracelet/lipgloss) |
| TUI Components | [Bubbles](https://github.com/charmbracelet/bubbles) |
| File Watching | [fsnotify](https://github.com/fsnotify/fsnotify) |
| JSON Parsing | [jsoniter](https://github.com/json-iterator/go) |
| CLI | [Cobra](https://github.com/spf13/cobra) |
| Logging | [zerolog](https://github.com/rs/zerolog) |

## Session Display

Each session in the list shows:
- Status indicator: `●` (active), `○` (idle), `◌` (stale)
- Project display name
- Git branch (if available)
- Top tool usage counts
- Token usage (input/output)

## Activity Types

The monitor tracks the following activity types:
- **Messages**: User prompts and assistant responses
- **Tool Use**: Read, Edit, Write, Bash, Glob, Grep, Task, WebFetch, WebSearch, etc.
- **Thinking**: Model reasoning blocks
- **Errors**: Error messages and failed operations

## License

MIT

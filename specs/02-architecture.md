# Architecture Specification

## Project Structure

```
claude-code-monitor/
├── pyproject.toml
├── README.md
├── specs/                           # Specification documents
│   ├── 00-overview.md
│   ├── 01-user-experience.md
│   ├── 02-architecture.md
│   ├── 03-data-models.md
│   ├── 04-jsonl-parsing.md
│   ├── 05-widgets.md
│   ├── 06-styling.md
│   └── 07-implementation-phases.md
├── src/
│   └── ccm/
│       ├── __init__.py
│       ├── __main__.py              # Entry point
│       ├── app.py                   # Main Textual application
│       ├── cli.py                   # CLI with typer
│       ├── config.py                # Configuration management
│       ├── constants.py             # App constants
│       ├── models/
│       │   ├── __init__.py
│       │   ├── session.py           # Session data model
│       │   ├── activity.py          # Activity stream model
│       │   └── token_usage.py       # Token tracking model
│       ├── services/
│       │   ├── __init__.py
│       │   ├── session_watcher.py   # Watch ~/.claude/projects/
│       │   ├── jsonl_parser.py      # Parse session JSONL files
│       │   ├── path_decoder.py      # Decode encoded project paths
│       │   └── activity_stream.py   # Process and buffer activity events
│       ├── widgets/
│       │   ├── __init__.py
│       │   ├── header.py            # Top header bar
│       │   ├── session_list.py      # Left panel session list
│       │   ├── session_item.py      # Individual session display
│       │   ├── log_stream.py        # Right panel log stream
│       │   ├── log_entry.py         # Individual log entry
│       │   ├── activity_bar.py      # Bottom activity bar
│       │   ├── help_overlay.py      # Help screen overlay
│       │   └── search_bar.py        # Search/filter input
│       └── styles/
│           ├── app.tcss             # Main application styles
│           ├── widgets.tcss         # Widget-specific styles
│           └── themes/
│               ├── dark.tcss        # Dark theme (default)
│               └── light.tcss       # Light theme
└── tests/
    ├── __init__.py
    ├── conftest.py                  # Pytest fixtures
    ├── test_parser.py               # JSONL parser tests
    ├── test_watcher.py              # Session watcher tests
    ├── test_path_decoder.py         # Path decoding tests
    └── test_models.py               # Data model tests
```

---

## Component Diagram

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              CLI (typer)                                    │
│                           ccm [options]                                     │
└─────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                          Textual App (app.py)                               │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                              Screen                                   │  │
│  │  ┌─────────────┐  ┌─────────────────────────────────────────────┐   │  │
│  │  │   Header    │  │              (spans full width)              │   │  │
│  │  └─────────────┘  └─────────────────────────────────────────────┘   │  │
│  │  ┌─────────────┐  ┌─────────────────────────────────────────────┐   │  │
│  │  │ SessionList │  │              LogStream                       │   │  │
│  │  │             │  │                                              │   │  │
│  │  │ - Item 1    │  │  [timestamp] [Tool] description              │   │  │
│  │  │ - Item 2    │  │  [timestamp] [Tool] description              │   │  │
│  │  │ - Item 3    │  │  ...                                         │   │  │
│  │  └─────────────┘  └─────────────────────────────────────────────┘   │  │
│  │  ┌──────────────────────────────────────────────────────────────┐   │  │
│  │  │                       ActivityBar                             │   │  │
│  │  └──────────────────────────────────────────────────────────────┘   │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────────────┘
                                    │
                    ┌───────────────┼───────────────┐
                    ▼               ▼               ▼
           ┌──────────────┐ ┌──────────────┐ ┌──────────────┐
           │ SessionWatcher│ │ JSONLParser  │ │ActivityStream│
           │              │ │              │ │              │
           │ - watch dirs │ │ - parse lines│ │ - buffer     │
           │ - detect new │ │ - extract    │ │ - emit events│
           └──────────────┘ └──────────────┘ └──────────────┘
                    │               │               │
                    └───────────────┼───────────────┘
                                    ▼
                    ┌─────────────────────────────┐
                    │   ~/.claude/projects/       │
                    │   (JSONL session files)     │
                    └─────────────────────────────┘
```

---

## Data Flow

```
┌─────────────────────┐
│  ~/.claude/projects │
│  (JSONL files)      │
└──────────┬──────────┘
           │
           │ watchfiles monitors for changes
           ▼
┌─────────────────────┐
│  SessionWatcher     │
│  ─────────────────  │
│  - Detect new files │
│  - Track modified   │
│  - Map to sessions  │
└──────────┬──────────┘
           │
           │ file change events
           ▼
┌─────────────────────┐
│  JSONLParser        │
│  ─────────────────  │
│  - Read new lines   │
│  - Parse JSON       │
│  - Extract content  │
└──────────┬──────────┘
           │
           │ Activity objects
           ▼
┌─────────────────────┐
│  ActivityStream     │
│  ─────────────────  │
│  - Buffer events    │
│  - Aggregate stats  │
│  - Emit to widgets  │
└──────────┬──────────┘
           │
           │ reactive updates
           ▼
┌─────────────────────┐
│  Textual Widgets    │
│  ─────────────────  │
│  - Render UI        │
│  - Handle input     │
│  - Update display   │
└─────────────────────┘
```

---

## Service Responsibilities

### SessionWatcher
- Monitor `~/.claude/projects/` directory
- Detect new and modified `.jsonl` files
- Track file positions for incremental reading
- Emit events on changes
- Filter to recently active sessions (configurable window)

### JSONLParser
- Parse JSONL format line by line
- Extract message content (text, tool_use, tool_result)
- Handle malformed lines gracefully
- Extract metadata (timestamp, session ID, branch)

### PathDecoder
- Convert encoded paths to readable project names
- `/Users/Edwin/Projects/kalio/platform` ↔ `-Users-Edwin-Projects-kalio-platform`
- Extract meaningful short names for display

### ActivityStream
- Buffer incoming activities
- Aggregate token usage per session
- Count tool usage by type
- Provide reactive data for widgets
- Handle session lifecycle (new, active, stale)

---

## State Management

### Application State
```
AppState:
  sessions: dict[str, Session]      # session_id -> Session
  active_session_id: str | None     # Currently selected
  activities: dict[str, list[Activity]]  # session_id -> activities
  filter_text: str                  # Current search filter
  display_mode: DisplayMode         # dashboard | single | compact
```

### Reactive Updates
- Use Textual's reactive system for state changes
- Widgets subscribe to relevant state slices
- Efficient re-rendering on changes

---

## Configuration

### Config File Location
`~/.config/ccm/config.toml`

### Config Options
```toml
[display]
theme = "dark"              # dark | light
refresh_interval = 1.0      # seconds
activity_window = 300       # seconds to consider "active"

[behavior]
show_thinking = "collapsed" # collapsed | always | never
scroll_on_new = true        # auto-scroll to new entries
sound_on_error = false      # beep on errors

[paths]
claude_dir = "~/.claude"    # claude data directory
```

---

## Error Handling

### File System Errors
- Missing `~/.claude/projects/` → show setup instructions
- Permission denied → log warning, skip file
- Corrupted JSONL → skip line, continue

### Runtime Errors
- Session file deleted → remove from list gracefully
- Watch service crash → attempt restart with backoff

### User Feedback
- Status messages in activity bar
- Error details in expandable log entries

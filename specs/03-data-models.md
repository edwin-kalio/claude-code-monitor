# Data Models Specification

## Session Model

Represents a single Claude Code session.

### Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | `str` | Unique session UUID |
| `project_path` | `str` | Original filesystem path |
| `encoded_path` | `str` | Encoded path for `~/.claude/projects/` |
| `display_name` | `str` | Short name for UI (e.g., "kalio/platform") |
| `branch` | `str \| None` | Git branch name |
| `jsonl_path` | `Path` | Path to session JSONL file |
| `last_activity` | `datetime` | Timestamp of last activity |
| `created_at` | `datetime` | Session start time |
| `token_usage` | `TokenUsage` | Cumulative token usage |
| `tool_counts` | `dict[str, int]` | Count by tool type |
| `is_active` | `bool` | Has recent activity |
| `file_position` | `int` | Last read position in JSONL |

### Computed Properties

| Property | Type | Description |
|----------|------|-------------|
| `time_since_activity` | `timedelta` | Time since last activity |
| `activity_status` | `str` | "active" / "idle" / "stale" |
| `total_tools_used` | `int` | Sum of all tool counts |

### Activity Status Rules

| Status | Condition |
|--------|-----------|
| `active` | Last activity < 1 minute ago |
| `idle` | Last activity 1-5 minutes ago |
| `stale` | Last activity > 5 minutes ago |

---

## Activity Model

Represents a single activity event (tool use, message, etc.).

### Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | `str` | Unique activity ID |
| `session_id` | `str` | Parent session ID |
| `timestamp` | `datetime` | When activity occurred |
| `type` | `ActivityType` | Type of activity |
| `tool_name` | `str \| None` | Tool name (for tool_use/tool_result) |
| `content` | `str` | Summary text for display |
| `details` | `dict \| None` | Full input/output for expansion |
| `is_expanded` | `bool` | UI expansion state |

### ActivityType Enum

| Value | Description |
|-------|-------------|
| `message` | Assistant text message |
| `tool_use` | Tool invocation |
| `tool_result` | Tool execution result |
| `thinking` | Extended thinking block |
| `user_prompt` | User input |
| `error` | Error message |

### Content Summarization by Tool

| Tool | Summary Format |
|------|----------------|
| `Edit` | `Editing {basename}` |
| `Write` | `Writing {basename}` |
| `Read` | `Reading {basename}` |
| `Bash` | `Running: {command[:50]}` |
| `Glob` | `Searching: {pattern}` |
| `Grep` | `Grep: {pattern}` |
| `Task` | `Task: {description}` |
| `WebFetch` | `Fetching: {url}` |
| `WebSearch` | `Searching: {query}` |

---

## TokenUsage Model

Tracks token consumption for a session.

### Fields

| Field | Type | Description |
|-------|------|-------------|
| `input_tokens` | `int` | Total input tokens |
| `output_tokens` | `int` | Total output tokens |
| `cache_read_tokens` | `int` | Tokens read from cache |
| `cache_write_tokens` | `int` | Tokens written to cache |

### Computed Properties

| Property | Type | Description |
|----------|------|-------------|
| `total_tokens` | `int` | input + output |
| `formatted_input` | `str` | "12.4k" formatted |
| `formatted_output` | `str` | "3.2k" formatted |
| `cache_hit_rate` | `float` | Percentage of cache hits |

### Formatting Rules

| Range | Format |
|-------|--------|
| < 1,000 | "999" |
| 1,000 - 999,999 | "12.4k" |
| >= 1,000,000 | "1.2M" |

---

## ToolCount Model

Tracks tool usage counts per session.

### Structure

```
{
    "Edit": 5,
    "Read": 12,
    "Bash": 3,
    "Glob": 2,
    "Grep": 4,
    "Task": 1,
    "Write": 2
}
```

### Display Format

`Edit(5) Read(12) Bash(3)` - top 3 by count

---

## LogEntry Model

Represents a rendered log entry in the stream.

### Fields

| Field | Type | Description |
|-------|------|-------------|
| `activity` | `Activity` | Source activity |
| `formatted_time` | `str` | "14:32:15" |
| `formatted_tool` | `str` | "[Edit]" with color |
| `formatted_content` | `str` | Truncated summary |
| `can_expand` | `bool` | Has expandable details |

---

## AppState Model

Global application state.

### Fields

| Field | Type | Description |
|-------|------|-------------|
| `sessions` | `dict[str, Session]` | All known sessions |
| `active_session_id` | `str \| None` | Selected session |
| `display_mode` | `DisplayMode` | Current view mode |
| `filter_text` | `str` | Search filter |
| `is_loading` | `bool` | Initial load state |
| `error_message` | `str \| None` | Current error |

### DisplayMode Enum

| Value | Description |
|-------|-------------|
| `dashboard` | Split view (default) |
| `single` | Full-screen log |
| `compact` | Minimal view |

---

## Relationships

```
AppState
    │
    ├── sessions: dict[str, Session]
    │       │
    │       └── Session
    │               ├── token_usage: TokenUsage
    │               ├── tool_counts: dict[str, int]
    │               └── activities: list[Activity]
    │                       │
    │                       └── Activity
    │                               └── details: dict
    │
    └── active_session_id → Session.id
```

---

## Serialization

### From JSONL to Activity

```
JSONL Line:
{
  "timestamp": "2026-01-21T14:32:15.000Z",
  "message": {
    "content": [
      {"type": "tool_use", "name": "Edit", "input": {...}}
    ]
  }
}

→ Activity:
{
  "timestamp": datetime(2026, 1, 21, 14, 32, 15),
  "type": "tool_use",
  "tool_name": "Edit",
  "content": "Editing auth-service.ts",
  "details": {"file_path": "...", "old_string": "...", "new_string": "..."}
}
```

### Session Discovery

```
File: ~/.claude/projects/-Users-Edwin-Projects-kalio-platform/abc123.jsonl

→ Session:
{
  "id": "abc123",
  "project_path": "/Users/Edwin/Projects/kalio/platform",
  "encoded_path": "-Users-Edwin-Projects-kalio-platform",
  "display_name": "kalio/platform",
  "jsonl_path": Path("~/.claude/projects/-Users-.../abc123.jsonl")
}
```

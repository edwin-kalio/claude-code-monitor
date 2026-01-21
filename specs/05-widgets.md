# Widget Specifications

## Widget Hierarchy

```
App (MonitorApp)
├── Header
├── Container (main)
│   ├── SessionList
│   │   └── SessionItem (multiple)
│   └── LogStream
│       └── LogEntry (multiple)
├── ActivityBar
├── SearchBar (overlay)
└── HelpOverlay (overlay)
```

---

## Header Widget

### Purpose
Display application title and global status.

### Layout
```
┌─────────────────────────────────────────────────────────────────────────────┐
│  Claude Code Monitor                                           14:32:15 UTC │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Elements
| Element | Position | Content |
|---------|----------|---------|
| Title | Left | "Claude Code Monitor" |
| Clock | Right | Current time (HH:MM:SS UTC) |

### Behavior
- Clock updates every second
- Optional: flash on errors

---

## SessionList Widget

### Purpose
Display all active sessions with summary info.

### Layout
```
┌───────────────────────────────────┐
│  ACTIVE SESSIONS                  │
│  ─────────────────────────────────│
│  ▶ kalio/platform     [2m ago]   │
│    Branch: feature/auth           │
│    Tools: Edit(3) Bash(2)         │
│    Tokens: 12.4k in / 3.2k out    │
│                                   │
│  ○ other-project      [5m ago]   │
│    Branch: main                   │
│    Tools: Grep(1) Read(2)         │
│    Tokens: 8.1k in / 1.8k out     │
└───────────────────────────────────┘
```

### Properties
| Property | Type | Description |
|----------|------|-------------|
| `sessions` | `list[Session]` | Sessions to display |
| `selected_id` | `str \| None` | Currently selected |

### Methods
| Method | Description |
|--------|-------------|
| `select_next()` | Move selection down |
| `select_prev()` | Move selection up |
| `refresh()` | Update session list |

### Events Emitted
| Event | Payload | Trigger |
|-------|---------|---------|
| `SessionSelected` | `session_id` | Selection changes |

---

## SessionItem Widget

### Purpose
Display single session in the list.

### Layout
```
▶ kalio/platform     [2m ago]
  Branch: feature/auth
  Tools: Edit(3) Bash(2)
  Tokens: 12.4k in / 3.2k out
```

### Properties
| Property | Type | Description |
|----------|------|-------------|
| `session` | `Session` | Session data |
| `is_selected` | `bool` | Selection state |
| `is_compact` | `bool` | Compact display mode |

### Visual States
| State | Indicator |
|-------|-----------|
| Selected | `▶` prefix, highlighted background |
| Unselected | `○` prefix |
| Active | Green tint |
| Idle | Normal |
| Stale | Dim gray |

### Compact Mode
```
▶ kalio/platform [2m] Edit(3)
```

---

## LogStream Widget

### Purpose
Display scrolling log of activities for selected session.

### Layout
```
┌─────────────────────────────────────────────────────────────────┐
│  LOG STREAM: kalio/platform                                     │
│  ────────────────────────────────────────────────────────────── │
│                                                                 │
│  14:32:12 [Read] src/services/auth.ts                          │
│  > Reading file to understand auth flow                         │
│                                                                 │
│  14:32:15 [Edit] src/services/auth.ts                          │
│  > Adding JWT validation logic                                  │
│  - const token = req.headers.auth...                           │
│  + const token = validateJWT(req...                            │
│                                                                 │
│  14:32:18 [Bash] bun run test                                  │
│  > Running test suite                                           │
│  ✓ 42 tests passed                                             │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### Properties
| Property | Type | Description |
|----------|------|-------------|
| `session_id` | `str \| None` | Session to display |
| `activities` | `list[Activity]` | Activities to show |
| `filter_text` | `str` | Search filter |
| `auto_scroll` | `bool` | Scroll to new entries |

### Methods
| Method | Description |
|--------|-------------|
| `scroll_up()` | Scroll view up |
| `scroll_down()` | Scroll view down |
| `scroll_to_top()` | Jump to beginning |
| `scroll_to_bottom()` | Jump to end |
| `expand_selected()` | Toggle entry expansion |
| `filter(text)` | Apply search filter |

### Keyboard Handling
| Key | Action |
|-----|--------|
| `↑` / `k` | Scroll up |
| `↓` / `j` | Scroll down |
| `g` | Go to top |
| `G` | Go to bottom |
| `Enter` | Expand/collapse entry |

---

## LogEntry Widget

### Purpose
Display single activity in the log stream.

### Layout (Collapsed)
```
14:32:15 [Edit] src/services/auth.ts
> Adding JWT validation logic
```

### Layout (Expanded)
```
14:32:15 [Edit] src/services/auth.ts
> Adding JWT validation logic
┌─────────────────────────────────────────┐
│ File: /Users/Edwin/.../auth.ts          │
│ ─────────────────────────────────────── │
│ - const token = req.headers.auth;       │
│ + const token = validateJWT(req.head... │
└─────────────────────────────────────────┘
```

### Properties
| Property | Type | Description |
|----------|------|-------------|
| `activity` | `Activity` | Activity data |
| `is_expanded` | `bool` | Expansion state |
| `is_highlighted` | `bool` | New entry highlight |

### Tool-Specific Rendering

**Edit/Write:**
```
14:32:15 [Edit] auth.ts
> Updating token validation
- old code...
+ new code...
```

**Bash:**
```
14:32:18 [Bash] $ bun run test
> Running test suite
✓ 42 tests passed (expanded shows full output)
```

**Read:**
```
14:32:12 [Read] auth.ts
> Reading authentication service
```

**Task:**
```
14:32:20 [Task] Research patterns
> Launching Explore agent
```

**Thinking (Collapsed):**
```
14:32:22 [Thinking...] (click to expand)
```

---

## ActivityBar Widget

### Purpose
Display current activity and progress.

### Layout
```
┌─────────────────────────────────────────────────────────────────────────────┐
│  CURRENT ACTIVITY                                                           │
│  ───────────────────────────────────────────────────────────────────────── │
│  🤖 Analyzing test results and preparing to fix failing assertions...       │
│                                                                             │
│  Todo: [■■■░░] 3/5 - Fix type errors in auth service                       │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Properties
| Property | Type | Description |
|----------|------|-------------|
| `current_message` | `str` | Latest assistant message |
| `todo_progress` | `tuple[int, int]` | (completed, total) |
| `current_todo` | `str` | Current in-progress item |

### Progress Bar
```
[■■■░░] 3/5
 ^^^   ^^^
 filled  total
```

---

## SearchBar Widget

### Purpose
Filter log entries by text.

### Layout
```
┌─────────────────────────────────────────────────────────────────────────────┐
│  Search: auth█                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Properties
| Property | Type | Description |
|----------|------|-------------|
| `value` | `str` | Current search text |
| `is_visible` | `bool` | Show/hide state |

### Behavior
- Show with `/` key
- Hide with `Esc`
- Filter updates in real-time
- Case-insensitive matching

---

## HelpOverlay Widget

### Purpose
Display keyboard shortcuts and help.

### Layout
```
┌─────────────────────────────────────────────────────────────────┐
│                        Keyboard Shortcuts                        │
│  ─────────────────────────────────────────────────────────────  │
│                                                                  │
│  Navigation                    Actions                           │
│  ──────────                    ───────                           │
│  Tab        Next session       Enter    Expand entry             │
│  Shift+Tab  Prev session       /        Search                   │
│  ↑/k        Scroll up          f        Fullscreen               │
│  ↓/j        Scroll down        r        Refresh                  │
│  g          Go to top          q        Quit                     │
│  G          Go to bottom       ?        This help                │
│                                                                  │
│                         Press any key to close                   │
└─────────────────────────────────────────────────────────────────┘
```

### Behavior
- Show with `?` key
- Dismiss with any key
- Centered overlay
- Semi-transparent background

---

## Widget Communication

### Event Flow

```
SessionList                    LogStream
    │                              │
    │ SessionSelected(id)          │
    └──────────────────────────────┤
                                   │
                                   ▼
                            Load activities
                            for session
                                   │
                                   │ ActivitiesLoaded
                                   ▼
                            Render entries
```

### Shared State

Widgets access shared `AppState` via app reference:
- `self.app.state.sessions`
- `self.app.state.active_session_id`
- `self.app.state.display_mode`

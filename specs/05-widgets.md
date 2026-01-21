# Widget Specifications

## Widget Hierarchy

```
App (Model)
├── Header
├── Container (main)
│   ├── ProcessList (Running Agents)
│   │   └── ProcessItem (multiple, scrollable)
│   └── LogStream
│       └── LogEntry (multiple)
├── ActivityBar
├── SearchBar (overlay)
└── HelpOverlay (overlay)
```

---

## Header Widget

### Purpose
Display application title with ASCII art logo, clock, and flash messages.

### Layout (Full - Wide Terminals)
```
┌─────────────────────────────────────────────────────────────────────────────┐
│  █▀▀ █▀▀ █▀▄▀█                                         Claude Code Monitor  │
│  █▄▄ █▄▄ █ ▀ █                                                   14:32:15  │
│  ─────────────                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Layout (Compact - Narrow Terminals)
```
┌─────────────────────────────────────────────────────────────────────────────┐
│  ◈ CCM                                                          14:32:15   │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Elements
| Element | Position | Content |
|---------|----------|---------|
| Logo | Left | ASCII art "CCM" with gradient (orange/coral) |
| Subtitle | Right | "Claude Code Monitor" (italic) |
| Clock | Right | Current time (HH:MM:SS) |
| Flash | Right | Temporary status messages |

### Gradient Colors
```go
gradientColors := []lipgloss.Color{
    "#ff7b72", // Coral
    "#ff8c66", // Light coral
    "#ffa657", // Orange
}
```

### Behavior
- Clock updates every second
- Flash messages auto-clear after 3 seconds
- Switches to compact mode when `width < logoWidth + 25`

---

## ProcessList Widget (Running Agents)

### Purpose
Display all running Claude Code agents with CPU/status info. Supports scrolling when multiple agents are present.

### Layout
```
┌───────────────────────────────────┐
│  Running Agents                   │
│  ─────────────────────────────────│
│  ● kalio                04:03:56  25.3% │
│  ○ other-project        00:15:22   3.1% │
│  ◌ idle-project         01:45:00   0.2% │
│                                   │
│                              1/2  │  ← Pagination indicator
└───────────────────────────────────┘
```

### Properties
| Property | Type | Description |
|----------|------|-------------|
| `processes` | `[]process.Process` | Running agents |
| `width` | `int` | Component width |
| `height` | `int` | Component height |

### Methods
| Method | Description |
|--------|-------------|
| `SetProcesses([]Process)` | Update process list |
| `SetDimensions(w, h)` | Set component size with scrolling support |
| `SelectedProcess()` | Get currently selected process |
| `Focus()` / `Blur()` | Focus management |

### Scrolling

Uses bubbles `list.Model` with built-in scrolling:

| Key | Action |
|-----|--------|
| `↑` / `k` | Move selection up |
| `↓` / `j` | Move selection down |
| `PgUp` | Page up |
| `PgDn` | Page down |
| `g` / `Home` | Go to top |
| `G` / `End` | Go to bottom |

**Pagination**: Shows `1/3` style indicator when items overflow

### Events Emitted
| Event | Payload | Trigger |
|-------|---------|---------|
| `SelectionMsg` | `Process` | Process selected with Enter |

---

## ProcessItem Display

### Purpose
Display single running agent in the list (single-line format for density).

### Layout
```
● kalio                  04:03:56  25.3%
│ │                      │         │
│ │                      │         └── CPU percentage
│ │                      └── Elapsed time
│ └── Project name (max 22 chars, truncated with ...)
└── Status icon
```

### Visual States
| CPU Usage | Status Icon | Style |
|-----------|-------------|-------|
| > 10% (active) | `●` (filled) | Highlighted/active |
| 1-10% (working) | `○` (open) | Normal |
| < 1% (idle) | `◌` (dotted) | Stale/dim |
| Selected | Any | Selected highlight |

### Item Format
```
%s %-22s %12s %5.1f%%
│  │         │      └── CPU with 1 decimal
│  │         └── Elapsed time (right-aligned, 12 chars)
│  └── Project name (left-aligned, 22 chars max)
└── Status icon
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
ProcessList                    LogStream
    │                              │
    │ SelectionMsg(Process)        │
    └──────────────────────────────┤
                                   │
                                   ▼
                            Match process to session
                            via WorkingDir
                                   │
                                   │ Load activities
                                   ▼
                            Render entries
```

### Shared State

Widgets access shared state via app model:
- `m.processes` - Running Claude agents
- `m.activeSessionID` - Selected session for log display
- `m.displayMode` - Dashboard/Single/Compact mode
- `m.focused` - Which component has keyboard focus

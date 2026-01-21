# User Experience Specification

## Interface Layout

```
┌─────────────────────────────────────────────────────────────────────────────┐
│  Claude Code Monitor                                           14:32:15 UTC │
├───────────────────────────────────┬─────────────────────────────────────────┤
│  ACTIVE SESSIONS                  │  LOG STREAM: kalio/platform             │
│  ─────────────────────────────────│  ────────────────────────────────────── │
│  ▶ kalio/platform     [2m ago]   │                                         │
│    Branch: feature/auth           │  14:32:12 [Read] src/services/auth.ts   │
│    Tools: Edit(3) Bash(2)         │  > Reading file to understand auth flow │
│    Tokens: 12.4k in / 3.2k out    │                                         │
│                                   │  14:32:15 [Edit] src/services/auth.ts   │
│  ○ other-project      [5m ago]   │  > Adding JWT validation logic          │
│    Branch: main                   │  - const token = req.headers.auth...    │
│    Tools: Grep(1) Read(2)         │  + const token = validateJWT(req...     │
│    Tokens: 8.1k in / 1.8k out     │                                         │
│                                   │  14:32:18 [Bash] bun run test           │
│                                   │  > Running test suite                   │
│                                   │  ✓ 42 tests passed                      │
│                                   │                                         │
├───────────────────────────────────┴─────────────────────────────────────────┤
│  CURRENT ACTIVITY                                                           │
│  ───────────────────────────────────────────────────────────────────────── │
│  🤖 Analyzing test results and preparing to fix failing assertions...       │
│                                                                             │
│  Todo: [■■■░░] 3/5 - Fix type errors in auth service                       │
└─────────────────────────────────────────────────────────────────────────────┘
  [Tab] Switch session  [Enter] Expand  [q] Quit  [/] Filter  [?] Help
```

---

## Panel Descriptions

### Header Bar
- Application title: "Claude Code Monitor"
- Current time (UTC)
- Optional: total token usage across all sessions

### Session List (Left Panel)
- List of all active sessions
- Each session shows:
  - Project name (decoded from path)
  - Time since last activity
  - Git branch (if available)
  - Tool usage counts by type
  - Token usage (input/output)
- Visual indicators:
  - `▶` Active/selected session
  - `○` Inactive session
  - Color coding for activity recency

### Log Stream (Right Panel)
- Real-time scrolling log of selected session
- Each entry shows:
  - Timestamp (HH:MM:SS)
  - Tool name in brackets with color coding
  - Brief description of action
  - Relevant details (filename, command, etc.)
- Expandable entries for full details

### Activity Bar (Bottom)
- Current assistant message/action
- Todo progress bar if available
- Status indicators

### Footer
- Keyboard shortcut hints

---

## Keyboard Interactions

| Key | Action |
|-----|--------|
| `Tab` | Switch to next session |
| `Shift+Tab` | Switch to previous session |
| `Enter` | Expand/collapse selected log entry |
| `↑` / `k` | Scroll log up |
| `↓` / `j` | Scroll log down |
| `g` | Go to top of log |
| `G` | Go to bottom of log |
| `q` | Quit application |
| `/` | Open search/filter |
| `Esc` | Close search/cancel |
| `f` | Toggle fullscreen log panel |
| `?` | Show help overlay |
| `r` | Refresh session list |

---

## Display Modes

### 1. Dashboard (Default)
- Split view: session list + log stream
- Activity bar at bottom
- Best for monitoring multiple sessions

### 2. Single Session
- Full screen log stream
- Maximizes log visibility
- Toggle with `f` key

### 3. Compact
- Minimal view showing only:
  - Session names
  - Current tool being used
  - Basic status
- Useful for small terminal windows

---

## Color Scheme

### Tool Colors
| Tool Type | Color | Hex |
|-----------|-------|-----|
| Edit, Write | Green | `#50fa7b` |
| Bash | Yellow | `#f1fa8c` |
| Read, Glob, Grep | Blue | `#8be9fd` |
| Task | Purple | `#bd93f9` |
| WebFetch, WebSearch | Orange | `#ffb86c` |
| Error | Red | `#ff5555` |

### Status Colors
| Status | Color |
|--------|-------|
| Active session | Bright white |
| Inactive session | Dim gray |
| Recent activity (<1m) | Green tint |
| Stale activity (>5m) | Yellow tint |

---

## Responsive Behavior

### Minimum Size
- Width: 80 columns
- Height: 24 rows

### Narrow Terminal (<100 cols)
- Hide session details, show only name
- Truncate log entries

### Wide Terminal (>150 cols)
- Show additional columns in session list
- Full file paths in log entries

---

## Loading States

### Initial Load
```
┌─────────────────────────────────────────────────────────────────┐
│  Claude Code Monitor                                            │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│                    Scanning for sessions...                     │
│                    ████████░░░░░░░░░░░░                        │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### No Active Sessions
```
┌─────────────────────────────────────────────────────────────────┐
│  ACTIVE SESSIONS                                                │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│           No active Claude Code sessions found                  │
│                                                                 │
│           Start a session with: claude                          │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

---

## Notifications

### Visual Alerts
- Flash border on new activity
- Highlight new log entries briefly
- Badge count for unread entries when scrolled up

### Optional Sound
- Configurable beep on errors
- Disabled by default

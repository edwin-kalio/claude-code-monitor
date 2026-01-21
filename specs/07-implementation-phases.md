# Implementation Phases

## Overview

The implementation is divided into 5 phases, each building on the previous. Each phase results in a working (if limited) application.

---

## Phase 1: Core Infrastructure

**Goal:** Project setup and core services that parse Claude Code session data.

### Tasks

- [ ] Initialize project with `pyproject.toml`
- [ ] Set up `uv` for dependency management
- [ ] Create package structure (`src/ccm/`)
- [ ] Implement data models
  - [ ] `Session` model
  - [ ] `Activity` model
  - [ ] `TokenUsage` model
- [ ] Implement `PathDecoder` service
  - [ ] Encode/decode project paths
  - [ ] Extract display names
- [ ] Implement `JSONLParser` service
  - [ ] Parse JSONL lines
  - [ ] Extract activities from content
  - [ ] Handle all tool types
- [ ] Implement `SessionWatcher` service
  - [ ] Discover existing sessions
  - [ ] Track file positions
  - [ ] Incremental reading
- [ ] Write unit tests for services

### Deliverables

- Working parser that can read Claude Code session files
- Tests passing for all parsing scenarios
- CLI that dumps parsed sessions to stdout (for testing)

### Verification

```bash
# Test parser
uv run pytest tests/test_parser.py -v

# Test session discovery
uv run python -c "from ccm.services import SessionWatcher; print(SessionWatcher().discover())"
```

---

## Phase 2: TUI Foundation

**Goal:** Basic Textual application with session list and log stream.

### Tasks

- [ ] Create main `MonitorApp` class
- [ ] Implement `Header` widget
- [ ] Implement `SessionList` widget
  - [ ] Display sessions
  - [ ] Selection handling
  - [ ] Keyboard navigation
- [ ] Implement `SessionItem` widget
  - [ ] Render session info
  - [ ] Visual states (selected, active, stale)
- [ ] Implement `LogStream` widget
  - [ ] Display activities
  - [ ] Scrolling
  - [ ] Basic formatting
- [ ] Implement `LogEntry` widget
  - [ ] Render different tool types
  - [ ] Collapsed state
- [ ] Set up CSS styling
  - [ ] Layout grid
  - [ ] Color scheme
- [ ] Implement basic keyboard bindings
  - [ ] Tab for session switching
  - [ ] Arrow keys for scrolling
  - [ ] q to quit

### Deliverables

- TUI that displays sessions and their activities
- Static data (no real-time updates yet)
- Basic navigation working

### Verification

```bash
# Launch app with test data
uv run ccm --test-mode

# Manual testing:
# - Sessions visible in left panel
# - Tab switches between sessions
# - Log shows activities for selected session
# - Scrolling works
# - q quits
```

---

## Phase 3: Real-Time Features

**Goal:** Live updates as Claude Code sessions generate new activity.

### Tasks

- [ ] Integrate `watchfiles` for file monitoring
- [ ] Implement `ActivityStream` service
  - [ ] Buffer incoming activities
  - [ ] Emit events for new activities
- [ ] Connect watcher to UI
  - [ ] Reactive updates when files change
  - [ ] New sessions appear automatically
  - [ ] Activities stream in real-time
- [ ] Implement auto-scroll behavior
  - [ ] Follow new entries
  - [ ] Pause when user scrolls up
- [ ] Add activity timestamps
- [ ] Implement token usage tracking
  - [ ] Aggregate per session
  - [ ] Display in session item
- [ ] Implement tool counting
  - [ ] Track usage by tool type
  - [ ] Display counts
- [ ] Add new entry highlighting
  - [ ] Brief highlight animation
  - [ ] Fade to normal

### Deliverables

- Real-time activity monitoring
- Token and tool usage tracking
- Auto-scrolling log stream

### Verification

```bash
# Terminal 1: Start monitor
uv run ccm

# Terminal 2: Start Claude Code
cd ~/Projects/some-project
claude

# Perform actions in Claude Code
# Verify they appear in monitor in real-time
```

---

## Phase 4: Polish

**Goal:** Full-featured application with search, expansion, and help.

### Tasks

- [ ] Implement `ActivityBar` widget
  - [ ] Current message display
  - [ ] Todo progress bar
- [ ] Implement log entry expansion
  - [ ] Toggle with Enter
  - [ ] Show full details
  - [ ] Diff display for Edit
  - [ ] Full output for Bash
- [ ] Implement thinking block handling
  - [ ] Collapsed by default
  - [ ] Expand indicator
- [ ] Implement `SearchBar` widget
  - [ ] Show with `/`
  - [ ] Filter log entries
  - [ ] Case-insensitive matching
- [ ] Implement `HelpOverlay` widget
  - [ ] Show with `?`
  - [ ] Display all shortcuts
- [ ] Add fullscreen mode
  - [ ] Toggle with `f`
  - [ ] Hide session list
- [ ] Add compact mode
  - [ ] Minimal session display
- [ ] Implement configuration
  - [ ] Config file loading
  - [ ] Theme selection
- [ ] Add CLI options
  - [ ] `--session` flag
  - [ ] `--project` flag
  - [ ] `--theme` flag

### Deliverables

- Full-featured TUI application
- Search and filter functionality
- Expandable log entries
- Help overlay
- Configuration support

### Verification

```bash
# Test all features
uv run ccm

# Test specific session
uv run ccm --session abc123

# Test project filter
uv run ccm --project ~/Projects/kalio

# Test light theme
uv run ccm --theme light
```

---

## Phase 5: Distribution

**Goal:** Package for distribution via PyPI and Homebrew.

### Tasks

- [ ] Finalize `pyproject.toml`
  - [ ] Metadata
  - [ ] Entry points
  - [ ] Dependencies
- [ ] Write README.md
  - [ ] Installation instructions
  - [ ] Usage examples
  - [ ] Screenshots
- [ ] Create CHANGELOG.md
- [ ] Set up GitHub Actions
  - [ ] Run tests on PR
  - [ ] Build and publish to PyPI
- [ ] Publish to PyPI
  - [ ] Create account
  - [ ] Upload package
- [ ] Create Homebrew formula
  - [ ] Submit to homebrew-core or tap
- [ ] Create release
  - [ ] Tag version
  - [ ] Write release notes

### Deliverables

- Published PyPI package
- Homebrew formula
- Documentation
- CI/CD pipeline

### Verification

```bash
# Install from PyPI
pip install claude-code-monitor
ccm --version

# Install from Homebrew
brew install ccm
ccm --version
```

---

## Timeline Estimates

| Phase | Complexity | Dependencies |
|-------|------------|--------------|
| Phase 1 | Medium | None |
| Phase 2 | Medium | Phase 1 |
| Phase 3 | High | Phase 2 |
| Phase 4 | Medium | Phase 3 |
| Phase 5 | Low | Phase 4 |

---

## Risk Mitigation

### Technical Risks

| Risk | Mitigation |
|------|------------|
| JSONL format changes | Defensive parsing, skip unknown fields |
| Large session files | Stream parsing, don't load entire file |
| File permission issues | Graceful error handling |
| Textual API changes | Pin dependency version |

### Schedule Risks

| Risk | Mitigation |
|------|------------|
| Scope creep | Strict phase boundaries |
| Complex features | MVP first, polish later |
| Testing gaps | Write tests per phase |

---

## Success Criteria

### MVP (Phase 3 Complete)
- [ ] Displays all active Claude Code sessions
- [ ] Shows real-time activity as it happens
- [ ] Basic navigation and scrolling
- [ ] Usable for monitoring multiple agents

### Full Release (Phase 5 Complete)
- [ ] Installable via `pip` or `brew`
- [ ] Documented with examples
- [ ] All features working
- [ ] Stable with no major bugs

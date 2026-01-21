# Claude Code Monitor (ccm) - Project Overview

## Vision

A beautiful terminal UI application for monitoring multiple Claude Code agents in real-time. Think `htop` meets Claude Code - a split-pane dashboard showing all active sessions, their log streams, tool usage, and conversation content.

---

## Quick Start

```bash
ccm                    # Start monitor
ccm --session <id>     # Focus on specific session
ccm --project <path>   # Filter to specific project
```

---

## Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| **Project Location** | `~/Projects/claude-code-monitor` | Standalone project |
| **Thinking Blocks** | Collapsed by default | Show indicator, expand on Enter |
| **Historical Data** | Live only | Activity since monitor started |

---

## Tech Stack

| Component | Technology | Rationale |
|-----------|------------|-----------|
| **Language** | Python 3.11+ | Rich ecosystem, fast prototyping |
| **TUI Framework** | Textual | Modern async TUI, CSS styling |
| **File Watching** | watchfiles | Fast, efficient FS monitoring |
| **JSON Parsing** | orjson | Fast JSONL parsing |
| **CLI** | typer | Clean CLI interface |

---

## Spec Documents

| File | Description |
|------|-------------|
| `00-overview.md` | This file - project overview |
| `01-user-experience.md` | UI mockups, interactions, display modes |
| `02-architecture.md` | Project structure, data flow, components |
| `03-data-models.md` | Session, Activity, TokenUsage models |
| `04-jsonl-parsing.md` | Claude Code session file format and parsing |
| `05-widgets.md` | TUI widget specifications |
| `06-styling.md` | Textual CSS and theming |
| `07-implementation-phases.md` | Development roadmap |

---

## Dependencies

```toml
[project]
name = "claude-code-monitor"
version = "0.1.0"
requires-python = ">=3.11"
dependencies = [
    "textual>=0.47.0",
    "watchfiles>=0.21.0",
    "orjson>=3.9.0",
    "typer>=0.9.0",
    "rich>=13.0.0",
]

[project.scripts]
ccm = "ccm.__main__:main"
```

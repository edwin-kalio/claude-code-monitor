# Styling Specification

## Textual CSS Overview

Textual uses a CSS-like syntax (TCSS) for styling widgets. Styles are defined in `.tcss` files and loaded by the application.

---

## File Structure

```
src/ccm/styles/
├── app.tcss           # Main application layout
├── widgets.tcss       # Widget-specific styles
└── themes/
    ├── dark.tcss      # Dark theme (default)
    └── light.tcss     # Light theme
```

---

## Color Palette

### Dark Theme

| Variable | Hex | Usage |
|----------|-----|-------|
| `$background` | `#1e1e2e` | Main background |
| `$surface` | `#313244` | Panel backgrounds |
| `$surface-light` | `#45475a` | Elevated surfaces |
| `$text` | `#cdd6f4` | Primary text |
| `$text-muted` | `#a6adc8` | Secondary text |
| `$primary` | `#89b4fa` | Primary accent |
| `$secondary` | `#f5c2e7` | Secondary accent |
| `$success` | `#a6e3a1` | Success/green |
| `$warning` | `#f9e2af` | Warning/yellow |
| `$error` | `#f38ba8` | Error/red |
| `$border` | `#585b70` | Border color |

### Tool Colors

| Tool | Color | Variable |
|------|-------|----------|
| Edit, Write | Green | `$tool-edit: #a6e3a1` |
| Bash | Yellow | `$tool-bash: #f9e2af` |
| Read, Glob, Grep | Blue | `$tool-read: #89b4fa` |
| Task | Purple | `$tool-task: #cba6f7` |
| WebFetch, WebSearch | Orange | `$tool-web: #fab387` |
| Error | Red | `$tool-error: #f38ba8` |
| Thinking | Gray | `$tool-thinking: #a6adc8` |

---

## Main Layout (app.tcss)

```css
/* Application root */
Screen {
    layout: grid;
    grid-size: 2 3;
    grid-columns: 1fr 2fr;
    grid-rows: 3 1fr 5;
    background: $background;
}

/* Header spans full width */
#header {
    column-span: 2;
    height: 3;
    background: $surface;
    border-bottom: solid $border;
    padding: 0 2;
}

/* Session list - left column */
#session-list {
    row-span: 1;
    border: solid $border;
    border-title-color: $primary;
    background: $surface;
    scrollbar-gutter: stable;
}

/* Log stream - right column */
#log-stream {
    row-span: 1;
    border: solid $border;
    border-title-color: $primary;
    background: $surface;
    scrollbar-gutter: stable;
}

/* Activity bar spans full width */
#activity-bar {
    column-span: 2;
    height: 5;
    border-top: solid $border;
    background: $surface;
    padding: 1 2;
}
```

---

## Widget Styles (widgets.tcss)

### Header

```css
#header {
    layout: horizontal;
}

#header .title {
    width: auto;
    text-style: bold;
    color: $primary;
}

#header .clock {
    width: auto;
    dock: right;
    color: $text-muted;
}
```

### Session List

```css
#session-list {
    border-title-align: left;
}

.session-item {
    height: auto;
    padding: 1;
    margin: 0 1 1 1;
    background: $surface;
}

.session-item:hover {
    background: $surface-light;
}

.session-item.selected {
    background: $primary 20%;
    border-left: thick $primary;
}

.session-item .name {
    text-style: bold;
    color: $text;
}

.session-item .time {
    color: $text-muted;
    text-align: right;
}

.session-item .branch {
    color: $secondary;
}

.session-item .tools {
    color: $text-muted;
}

.session-item .tokens {
    color: $text-muted;
}

/* Activity status colors */
.session-item.active .name {
    color: $success;
}

.session-item.idle .name {
    color: $warning;
}

.session-item.stale .name {
    color: $text-muted;
}
```

### Log Stream

```css
#log-stream {
    border-title-align: left;
}

.log-entry {
    height: auto;
    padding: 0 1;
    margin-bottom: 1;
}

.log-entry.highlighted {
    background: $primary 10%;
}

.log-entry .timestamp {
    color: $text-muted;
    width: 10;
}

.log-entry .tool-name {
    width: 8;
    text-style: bold;
}

/* Tool-specific colors */
.log-entry .tool-name.edit { color: $tool-edit; }
.log-entry .tool-name.write { color: $tool-edit; }
.log-entry .tool-name.bash { color: $tool-bash; }
.log-entry .tool-name.read { color: $tool-read; }
.log-entry .tool-name.glob { color: $tool-read; }
.log-entry .tool-name.grep { color: $tool-read; }
.log-entry .tool-name.task { color: $tool-task; }
.log-entry .tool-name.web { color: $tool-web; }
.log-entry .tool-name.error { color: $tool-error; }
.log-entry .tool-name.thinking { color: $tool-thinking; }

.log-entry .content {
    color: $text;
}

.log-entry .description {
    color: $text-muted;
    text-style: italic;
}

/* Diff display */
.log-entry .diff-remove {
    color: $error;
}

.log-entry .diff-add {
    color: $success;
}

/* Expanded details */
.log-entry .details {
    margin-top: 1;
    padding: 1;
    background: $background;
    border: round $border;
}
```

### Activity Bar

```css
#activity-bar {
    layout: vertical;
}

#activity-bar .label {
    text-style: bold;
    color: $text-muted;
    margin-bottom: 1;
}

#activity-bar .message {
    color: $text;
}

#activity-bar .progress-container {
    layout: horizontal;
    height: 1;
}

#activity-bar .progress-bar {
    width: 20;
    background: $surface-light;
}

#activity-bar .progress-fill {
    background: $primary;
}

#activity-bar .progress-text {
    margin-left: 1;
    color: $text-muted;
}
```

### Search Bar

```css
#search-bar {
    dock: top;
    height: 3;
    background: $surface;
    border: solid $primary;
    padding: 0 1;
    display: none;
}

#search-bar.visible {
    display: block;
}

#search-bar Input {
    background: $background;
    border: none;
}

#search-bar Input:focus {
    border: none;
}
```

### Help Overlay

```css
#help-overlay {
    align: center middle;
    background: $background 80%;
    display: none;
}

#help-overlay.visible {
    display: block;
}

#help-overlay .content {
    width: 60;
    height: auto;
    max-height: 80%;
    background: $surface;
    border: double $primary;
    padding: 1 2;
}

#help-overlay .title {
    text-align: center;
    text-style: bold;
    color: $primary;
    margin-bottom: 1;
}

#help-overlay .section {
    margin-bottom: 1;
}

#help-overlay .section-title {
    text-style: underline;
    color: $text;
}

#help-overlay .shortcut {
    color: $secondary;
    width: 12;
}

#help-overlay .description {
    color: $text-muted;
}
```

---

## Responsive Styles

```css
/* Narrow terminals */
@media (width < 100) {
    #session-list {
        width: 30;
    }

    .session-item .branch,
    .session-item .tools,
    .session-item .tokens {
        display: none;
    }
}

/* Very narrow terminals */
@media (width < 80) {
    Screen {
        grid-columns: 1fr;
    }

    #session-list {
        display: none;
    }
}

/* Wide terminals */
@media (width > 150) {
    #session-list {
        width: 45;
    }

    .log-entry .content {
        /* Show full paths */
    }
}
```

---

## Animations

```css
/* Highlight new entries */
@keyframes highlight-fade {
    0% { background: $primary 30%; }
    100% { background: transparent; }
}

.log-entry.new {
    animation: highlight-fade 2s ease-out;
}

/* Loading spinner */
@keyframes spin {
    from { }
    to { }
}

.loading-indicator {
    animation: spin 1s linear infinite;
}
```

---

## Theme Switching

### Dark Theme (default)
Defined in `themes/dark.tcss` with Catppuccin Mocha colors.

### Light Theme
Defined in `themes/light.tcss` with Catppuccin Latte colors:

```css
/* themes/light.tcss */
$background: #eff1f5;
$surface: #e6e9ef;
$surface-light: #dce0e8;
$text: #4c4f69;
$text-muted: #6c6f85;
$primary: #1e66f5;
$secondary: #ea76cb;
$success: #40a02b;
$warning: #df8e1d;
$error: #d20f39;
$border: #9ca0b0;
```

### Theme Loading

```python
# In app.py
CSS_PATH = [
    "styles/app.tcss",
    "styles/widgets.tcss",
    f"styles/themes/{config.theme}.tcss"
]
```

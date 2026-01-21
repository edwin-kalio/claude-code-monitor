# Process Scanner Specification

## Overview

The process scanner detects running Claude Code agents by scanning system processes. This provides real-time visibility into which Claude instances are active, their CPU usage, and elapsed runtime.

## Package Structure

```
internal/process/
└── scanner.go      # Process scanning using ps/lsof
```

---

## Process Type

```go
// internal/process/scanner.go

package process

// Process represents a running Claude Code process
type Process struct {
    PID        int
    CPU        float64   // CPU percentage
    Memory     float64   // Memory percentage
    ElapsedStr string    // e.g., "04:03:56" or "05-04:28:15"
    StartTime  time.Time
    WorkingDir string    // Current working directory
    Command    string    // "claude"
    Args       []string
    Project    string    // Derived from WorkingDir
}
```

---

## Scanner

```go
// Scanner scans for running Claude Code processes
type Scanner struct{}

// NewScanner creates a new process scanner
func NewScanner() *Scanner {
    return &Scanner{}
}

// Scan returns all running Claude Code processes
func (s *Scanner) Scan() ([]Process, error) {
    // 1. Run ps to find processes ending with "claude"
    // 2. Get working directory for each PID using lsof
    // 3. Deduplicate by working directory (keep highest CPU)
    // 4. Derive project name from path
    return processes, nil
}
```

---

## Detection Method

### Step 1: Find Claude Processes

```bash
ps -eo pid,pcpu,pmem,etime,comm
```

Output parsed for lines ending with `claude`:
```
  PID  %CPU %MEM     ELAPSED COMMAND
 1234  25.3  1.2    04:03:56 claude
 5678   3.1  0.8    00:15:22 claude
```

### Step 2: Get Working Directory

For each PID, run:
```bash
lsof -p <pid>
```

Parse output for `cwd` line:
```
COMMAND  PID USER   FD   TYPE DEVICE SIZE/OFF     NODE NAME
claude  1234 user  cwd    DIR    1,17     1088  291472 /Users/user/Projects/myproject
```

### Step 3: Deduplicate

Multiple Claude processes may exist for the same project (e.g., subprocesses). Keep the one with highest CPU usage as the "primary" process.

---

## Project Name Derivation

```go
// deriveProjectName extracts a project name from a path
func deriveProjectName(path string) string {
    // If in a Projects directory, extract relative path
    if strings.Contains(path, "/Projects/") {
        parts := strings.Split(path, "/Projects/")
        if len(parts) > 1 {
            return parts[1]  // e.g., "kalio" or "myorg/myproject"
        }
    }
    // Otherwise, use last path component
    return filepath.Base(path)
}
```

---

## Usage in Application

### Commands

```go
// internal/app/commands.go

// ProcessesMsg contains the list of running processes
type ProcessesMsg struct {
    Processes []process.Process
    Err       error
}

// scanProcesses scans for running Claude processes
func scanProcesses(scanner *process.Scanner) tea.Cmd {
    return func() tea.Msg {
        procs, err := scanner.Scan()
        return ProcessesMsg{Processes: procs, Err: err}
    }
}

// scanProcessesPeriodically returns a command that scans every 2 seconds
func scanProcessesPeriodically(scanner *process.Scanner) tea.Cmd {
    return tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
        procs, err := scanner.Scan()
        return ProcessesMsg{Processes: procs, Err: err}
    })
}
```

### Initialization

```go
// internal/app/app.go

type Model struct {
    // ...
    scanner   *process.Scanner
    processes []process.Process
}

func (m Model) Init() tea.Cmd {
    return tea.Batch(
        // ...
        scanProcesses(m.scanner),  // Initial scan
    )
}
```

### Update Handler

```go
// internal/app/update.go

func (m Model) handleProcesses(msg ProcessesMsg) (tea.Model, tea.Cmd) {
    if msg.Err != nil {
        m.err = msg.Err
        return m, scanProcessesPeriodically(m.scanner)
    }

    m.processes = msg.Processes
    m.processList = m.processList.SetProcesses(msg.Processes)
    m.loading = false

    // Auto-select first process if none selected
    if len(msg.Processes) > 0 && m.activeSessionID == "" {
        // Match process to session and load activities
        // ...
    }

    return m, scanProcessesPeriodically(m.scanner)
}
```

---

## Process ↔ Session Matching

When a process is selected, we need to find the corresponding session:

```go
// Match process working directory to session's encoded path
processEncodedPath := claude.EncodePath(proc.WorkingDir)

for _, session := range sessions {
    // Exact match
    if session.EncodedPath == processEncodedPath {
        return session
    }
    // Prefix match (process in subdirectory)
    if strings.HasPrefix(processEncodedPath, session.EncodedPath) {
        // Keep longest match
    }
}
```

This allows:
- Exact matches: `/Users/user/Projects/kalio` → `-Users-user-Projects-kalio`
- Subdirectory matches: Process in `kalio/backend` matches session for `kalio`

---

## Elapsed Time Formatting

```go
// FormatElapsed converts elapsed time string to readable format
func FormatElapsed(elapsed string) string {
    // Input: "04:03:56" (HH:MM:SS) or "05-04:28:15" (DD-HH:MM:SS)
    if strings.Contains(elapsed, "-") {
        parts := strings.Split(elapsed, "-")
        return fmt.Sprintf("%sd %s", parts[0], parts[1])
    }
    return elapsed
}
```

Output examples:
- `04:03:56` → `04:03:56`
- `05-04:28:15` → `5d 04:28:15`

---

## Platform Considerations

### macOS/Linux
- Uses `ps` and `lsof` commands (POSIX standard)
- Works out of the box

### Windows
- Would need alternative: `tasklist` and `handle.exe` or WMI queries
- Currently not implemented

---

## Performance

- Scan interval: 2 seconds (configurable)
- `ps` command: ~5-10ms
- `lsof` per process: ~20-50ms
- Total for 5 processes: ~150-300ms
- Acceptable overhead for periodic background task

// Package process provides functionality to scan for running Claude Code processes
package process

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Process represents a running Claude Code process
type Process struct {
	PID        int
	CPU        float64
	Memory     float64
	ElapsedStr string // e.g., "04:03:56" or "05-04:28:15"
	StartTime  time.Time
	WorkingDir string
	Command    string
	Args       []string
	Project    string // Derived from working dir
}

// Scanner scans for running Claude Code processes
type Scanner struct{}

// NewScanner creates a new process scanner
func NewScanner() *Scanner {
	return &Scanner{}
}

// Scan returns all running Claude Code processes
func (s *Scanner) Scan() ([]Process, error) {
	// Get basic process info using ps
	psOut, err := exec.Command("ps", "-eo", "pid,pcpu,pmem,etime,comm").Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run ps: %w", err)
	}

	// Parse ps output to find claude processes
	var pids []int
	pidInfo := make(map[int]struct {
		cpu     float64
		mem     float64
		elapsed string
	})

	scanner := bufio.NewScanner(bytes.NewReader(psOut))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Looking for lines ending with "claude" (exact match)
		if !strings.HasSuffix(line, "claude") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}

		pid, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}

		cpu, _ := strconv.ParseFloat(fields[1], 64)
		mem, _ := strconv.ParseFloat(fields[2], 64)
		elapsed := fields[3]

		pids = append(pids, pid)
		pidInfo[pid] = struct {
			cpu     float64
			mem     float64
			elapsed string
		}{cpu, mem, elapsed}
	}

	// Get working directories for each PID using lsof
	// Use a map to deduplicate by working directory, keeping highest CPU process
	byWorkDir := make(map[string]Process)
	for _, pid := range pids {
		info := pidInfo[pid]

		// Get working directory
		workDir := getWorkingDir(pid)
		if workDir == "" {
			continue // Skip processes without a working directory
		}

		// Derive project name from working directory
		project := deriveProjectName(workDir)

		proc := Process{
			PID:        pid,
			CPU:        info.cpu,
			Memory:     info.mem,
			ElapsedStr: info.elapsed,
			WorkingDir: workDir,
			Project:    project,
			Command:    "claude",
		}

		// Keep the process with higher CPU (more likely to be active)
		if existing, ok := byWorkDir[workDir]; !ok || proc.CPU > existing.CPU {
			byWorkDir[workDir] = proc
		}
	}

	// Convert map to slice
	processes := make([]Process, 0, len(byWorkDir))
	for _, proc := range byWorkDir {
		processes = append(processes, proc)
	}

	return processes, nil
}

// getWorkingDir gets the current working directory for a process
func getWorkingDir(pid int) string {
	out, err := exec.Command("lsof", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return ""
	}

	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, " cwd ") {
			// Parse lsof output - cwd line looks like:
			// node    2193 Edwin  cwd       DIR     1,17    1088    291472118 /Users/...
			fields := strings.Fields(line)
			if len(fields) >= 9 {
				return fields[len(fields)-1]
			}
		}
	}
	return ""
}

// deriveProjectName extracts a project name from a path
func deriveProjectName(path string) string {
	if path == "" {
		return "unknown"
	}

	// Get the last component of the path
	name := filepath.Base(path)
	if name == "." || name == "/" {
		return "unknown"
	}

	// If it's in a known projects directory, include parent context
	if strings.Contains(path, "/Projects/") {
		parts := strings.Split(path, "/Projects/")
		if len(parts) > 1 {
			return parts[1]
		}
	}

	return name
}

// FormatElapsed converts elapsed time string to a more readable format
func FormatElapsed(elapsed string) string {
	// Format: DD-HH:MM:SS or HH:MM:SS or MM:SS
	if strings.Contains(elapsed, "-") {
		parts := strings.Split(elapsed, "-")
		days := parts[0]
		time := parts[1]
		return fmt.Sprintf("%sd %s", days, time)
	}
	return elapsed
}

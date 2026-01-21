// Package parser provides JSONL parsing for Claude Code session files
package parser

import (
	"context"
	"io"
	"time"

	"github.com/eduardolat/ccm/internal/domain"
)

// Parser extracts activities from JSONL data
type Parser interface {
	// ParseLine parses a single JSONL line into activities
	ParseLine(line []byte) ([]domain.Activity, domain.TokenUsage, error)

	// ParseReader parses all lines from a reader
	ParseReader(ctx context.Context, r io.Reader) (<-chan ParseResult, error)
}

// ParseResult contains either activities or an error
type ParseResult struct {
	Activities []domain.Activity
	Usage      domain.TokenUsage
	LineNumber int
	Err        error
}

// LineMetadata contains extracted metadata from a JSONL line
type LineMetadata struct {
	UUID       string
	ParentUUID string
	SessionID  string
	Timestamp  time.Time
	CWD        string
	GitBranch  string
	Usage      domain.TokenUsage
}

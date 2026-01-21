package domain

import "fmt"

// TokenUsage tracks token consumption for a session
type TokenUsage struct {
	InputTokens      int64 // Total input tokens
	OutputTokens     int64 // Total output tokens
	CacheReadTokens  int64 // Tokens read from cache
	CacheWriteTokens int64 // Tokens written to cache
}

// Add accumulates token usage from another instance
func (t *TokenUsage) Add(other TokenUsage) {
	t.InputTokens += other.InputTokens
	t.OutputTokens += other.OutputTokens
	t.CacheReadTokens += other.CacheReadTokens
	t.CacheWriteTokens += other.CacheWriteTokens
}

// Total returns combined input + output tokens
func (t TokenUsage) Total() int64 {
	return t.InputTokens + t.OutputTokens
}

// FormattedInput returns human-readable input tokens (e.g., "12.4k")
func (t TokenUsage) FormattedInput() string {
	return formatTokenCount(t.InputTokens)
}

// FormattedOutput returns human-readable output tokens
func (t TokenUsage) FormattedOutput() string {
	return formatTokenCount(t.OutputTokens)
}

// CacheHitRate returns percentage of cache hits (0.0 - 1.0)
func (t TokenUsage) CacheHitRate() float64 {
	total := t.CacheReadTokens + t.CacheWriteTokens
	if total == 0 {
		return 0
	}
	return float64(t.CacheReadTokens) / float64(total)
}

// formatTokenCount formats token count for display
func formatTokenCount(count int64) string {
	switch {
	case count >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(count)/1_000_000)
	case count >= 1_000:
		return fmt.Sprintf("%.1fk", float64(count)/1_000)
	default:
		return fmt.Sprintf("%d", count)
	}
}

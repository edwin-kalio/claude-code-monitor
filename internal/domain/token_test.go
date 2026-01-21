package domain

import (
	"testing"
)

func TestTokenUsage_FormattedInput(t *testing.T) {
	tests := []struct {
		name   string
		tokens int64
		want   string
	}{
		{"zero", 0, "0"},
		{"small", 500, "500"},
		{"exactly 1k", 1000, "1.0k"},
		{"thousands", 12500, "12.5k"},
		{"millions", 1500000, "1.5M"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := TokenUsage{InputTokens: tt.tokens}
			if got := u.FormattedInput(); got != tt.want {
				t.Errorf("FormattedInput() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTokenUsage_FormattedOutput(t *testing.T) {
	tests := []struct {
		name   string
		tokens int64
		want   string
	}{
		{"zero", 0, "0"},
		{"small", 123, "123"},
		{"thousands", 5432, "5.4k"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := TokenUsage{OutputTokens: tt.tokens}
			if got := u.FormattedOutput(); got != tt.want {
				t.Errorf("FormattedOutput() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTokenUsage_Total(t *testing.T) {
	u := TokenUsage{
		InputTokens:      100,
		OutputTokens:     50,
		CacheReadTokens:  25,
		CacheWriteTokens: 10,
	}

	if got := u.Total(); got != 150 {
		t.Errorf("Total() = %v, want 150", got)
	}
}

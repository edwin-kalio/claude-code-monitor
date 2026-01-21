package domain

import "errors"

var (
	// ErrSessionNotFound indicates session doesn't exist
	ErrSessionNotFound = errors.New("session not found")

	// ErrInvalidJSONL indicates malformed JSONL data
	ErrInvalidJSONL = errors.New("invalid JSONL format")

	// ErrParseContent indicates content parsing failure
	ErrParseContent = errors.New("failed to parse content")

	// ErrFileNotAccessible indicates file permission/access issues
	ErrFileNotAccessible = errors.New("file not accessible")
)

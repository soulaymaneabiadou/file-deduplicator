package model

import "time"

// FileInfo holds metadata for a single file used in duplicate detection.
type FileInfo struct {
	Size  int64
	Path  string
	Mtime time.Time
}

// Result is the output of hashing one file: hash, metadata, or error.
type Result struct {
	Hash string
	Info FileInfo
	Err  error
}

// KeepStrategy selects which duplicate file to keep when deleting others.
type KeepStrategy string

const (
	KeepShallowest KeepStrategy = "shallowest"
	KeepLexical    KeepStrategy = "lexical"
	KeepFirst      KeepStrategy = "first"
	KeepNewest     KeepStrategy = "newest"
	KeepOldest     KeepStrategy = "oldest"
)

// validStrategies is the single source of truth for supported keep strategies.
var validStrategies = []KeepStrategy{
	KeepShallowest, KeepFirst, KeepLexical, KeepNewest, KeepOldest,
}

// ValidStrategies returns a copy of the supported keep strategies. Callers must not modify it.
func ValidStrategies() []KeepStrategy {
	cpy := make([]KeepStrategy, len(validStrategies))
	copy(cpy, validStrategies)
	return cpy
}

// ValidStrategy reports whether s is a supported keep strategy.
func ValidStrategy(s string) bool {
	for _, k := range validStrategies {
		if string(k) == s {
			return true
		}
	}
	return false
}

// ValidStrategyStrings returns the list of valid strategy names (for help/error messages).
func ValidStrategyStrings() []string {
	out := make([]string, len(validStrategies))
	for i, k := range validStrategies {
		out[i] = string(k)
	}
	return out
}

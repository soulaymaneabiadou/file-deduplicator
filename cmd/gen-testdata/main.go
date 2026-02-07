// gen-testdata generates a large test dataset for manual benchmarking or testing the kestrelwind tool.
// Run from the project root: go run ./cmd/gen-testdata
// This creates testdata/ with 10,000 files (~30 GB): 3,000 large (~10 MB each)
// and 7,000 small, with ~80% unique content (duplicates by design).
package main

import (
	"fmt"
	"os"
)

// Config controls how many files are generated and their sizes.
// Total files, UniqueRatio content groups (duplicates by design), first 30% are "large".
type Config struct {
	Total         int     // total number of files to create
	UniqueRatio   float64 // fraction of unique content groups (e.g. 0.8 → 80% unique)
	LargeFileSize int64   // size in bytes for "large" files (first 30%); 0 = skip large
}

// SmallFixture is a minimal config for fast tests (~30 files, all small so duplicates are detectable).
var SmallFixture = Config{
	Total:         30,
	UniqueRatio:   0.8,
	LargeFileSize: 0, // all small → same content format → duplicate groups
}

// LargeFixture is a larger config for integration tests (~500 files). Skipped when -short.
var LargeFixture = Config{
	Total:         500,
	UniqueRatio:   0.8,
	LargeFileSize: 0, // all small → duplicate groups
}

// Generate creates files in dir: uniqueCount = Total*UniqueRatio groups; first 30% large, rest small.
// Each file's content is (index % uniqueCount), so duplicates are predictable.
func Generate(dir string, cfg Config) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if cfg.UniqueRatio <= 0 || cfg.UniqueRatio > 1 {
		cfg.UniqueRatio = 0.8
	}
	uniqueCount := int(float64(cfg.Total) * cfg.UniqueRatio)
	if uniqueCount < 1 {
		uniqueCount = 1
	}
	largeCount := int(float64(cfg.Total) * 0.3)
	if largeCount > cfg.Total {
		largeCount = cfg.Total
	}
	largeSize := cfg.LargeFileSize
	if largeSize < 0 {
		largeSize = 0
	}

	for i := 0; i < cfg.Total; i++ {
		group := i % uniqueCount
		var data []byte
		var path string

		if i < largeCount && largeSize > 0 {
			data = make([]byte, largeSize)
			prefix := []byte(fmt.Sprintf("Large file group %d", group))
			if len(prefix) > len(data) {
				prefix = prefix[:len(data)]
			}
			copy(data, prefix)
			path = fmt.Sprintf("%s/large_%d.dat", dir, i)
		} else {
			data = []byte(fmt.Sprintf("Small file group %d\n", group))
			path = fmt.Sprintf("%s/small_%d.txt", dir, i)
		}

		if err := os.WriteFile(path, data, 0644); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}
	return nil
}

func main() {
	dir := "testdata"
	cfg := Config{
		Total:         10000,
		UniqueRatio:   0.8,
		LargeFileSize: 10 * 1024 * 1024, // 10 MB
	}
	if err := Generate(dir, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "done: %d files in %s/\n", cfg.Total, dir)
}

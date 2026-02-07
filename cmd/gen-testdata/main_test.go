package main

import (
	"path/filepath"
	"sync"
	"testing"

	"kestrelwind/internal/hasher"
	"kestrelwind/internal/model"
	"kestrelwind/internal/scanner"
)

// runPipeline scans dir, hashes files with one worker, and returns the hash→files store.
func runPipeline(t *testing.T, dir string) map[string][]model.FileInfo {
	t.Helper()
	paths := make(chan string, 100)
	results := make(chan model.Result, 100)
	store := map[string][]model.FileInfo{}
	var storeMu sync.Mutex
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		for path := range paths {
			hasher.ProcessFile(0, path, results)
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	go func() {
		_ = filepath.WalkDir(dir, scanner.WalkDirFunc([]string{}, paths))
		close(paths)
	}()

	for res := range results {
		if res.Err != nil {
			t.Fatal(res.Err)
		}
		storeMu.Lock()
		store[res.Hash] = append(store[res.Hash], res.Info)
		storeMu.Unlock()
	}
	return store
}

// expectedCounts returns expected distinct hashes and total files when all files use the same format
// (e.g. LargeFileSize=0 so all are small). Then distinct = uniqueCount, total = Total.
func expectedCounts(cfg Config) (uniqueHashes, totalFiles int) {
	uniqueHashes = int(float64(cfg.Total) * cfg.UniqueRatio)
	if uniqueHashes < 1 {
		uniqueHashes = 1
	}
	totalFiles = cfg.Total
	return uniqueHashes, totalFiles
}

// TestPipelineDuplicateDetection_Small uses the same generation logic as gen-testdata (small fixture).
func TestPipelineDuplicateDetection_Small(t *testing.T) {
	dir := t.TempDir()
	cfg := SmallFixture
	if err := Generate(dir, cfg); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	store := runPipeline(t, dir)

	uniqueHashes, totalFiles := expectedCounts(cfg)
	if len(store) != uniqueHashes {
		t.Errorf("expected %d distinct hashes, got %d", uniqueHashes, len(store))
	}
	var gotTotal int
	for _, files := range store {
		gotTotal += len(files)
	}
	if gotTotal != totalFiles {
		t.Errorf("expected %d files total, got %d", totalFiles, gotTotal)
	}
	dupsExpected := totalFiles - uniqueHashes
	var dupsGot int
	for _, files := range store {
		if len(files) >= 2 {
			dupsGot += len(files) - 1
		}
	}
	if dupsGot != dupsExpected {
		t.Errorf("expected %d duplicate (extra) files, got %d", dupsExpected, dupsGot)
	}
}

// TestPipelineDuplicateDetection_Large uses a larger fixture. Skipped when -short.
func TestPipelineDuplicateDetection_Large(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping large fixture in short mode")
	}
	dir := t.TempDir()
	cfg := LargeFixture
	if err := Generate(dir, cfg); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	store := runPipeline(t, dir)

	uniqueHashes, totalFiles := expectedCounts(cfg)
	if len(store) != uniqueHashes {
		t.Errorf("expected %d distinct hashes, got %d", uniqueHashes, len(store))
	}
	var gotTotal int
	for _, files := range store {
		gotTotal += len(files)
	}
	if gotTotal != totalFiles {
		t.Errorf("expected %d files total, got %d", totalFiles, gotTotal)
	}
}

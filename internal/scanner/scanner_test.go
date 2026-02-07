package scanner

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func TestWalkDirFunc_SendsRegularFiles(t *testing.T) {
	dir := t.TempDir()

	// Create files and a subdir
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "c.txt"), []byte("c"), 0644); err != nil {
		t.Fatal(err)
	}

	paths := make(chan string, 10)
	walk := WalkDirFunc([]string{}, paths)
	go func() {
		_ = filepath.WalkDir(dir, walk)
		close(paths)
	}()

	var got []string
	for p := range paths {
		got = append(got, p)
	}
	sort.Strings(got)

	want := []string{
		filepath.Join(dir, "a.txt"),
		filepath.Join(dir, "b.txt"),
		filepath.Join(sub, "c.txt"),
	}
	if len(got) != len(want) {
		t.Errorf("got %d paths, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if i >= len(got) || got[i] != want[i] {
			t.Errorf("paths: got %v, want %v", got, want)
			break
		}
	}
}

func TestWalkDirFunc_IgnoresDirs(t *testing.T) {
	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	gitDir := filepath.Join(dir, ".git")
	if err := os.MkdirAll(gitDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitDir, "ignored"), []byte("y"), 0644); err != nil {
		t.Fatal(err)
	}
	otherDir := filepath.Join(dir, "other")
	if err := os.MkdirAll(otherDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(otherDir, "included.txt"), []byte("z"), 0644); err != nil {
		t.Fatal(err)
	}

	paths := make(chan string, 10)
	walk := WalkDirFunc([]string{".git"}, paths)
	go func() {
		_ = filepath.WalkDir(dir, walk)
		close(paths)
	}()

	var got []string
	for p := range paths {
		got = append(got, p)
	}

	// Should have keep.txt and other/included.txt, not .git/ignored
	if len(got) != 2 {
		t.Errorf("got %d paths (expected 2), paths: %v", len(got), got)
	}
	hasKeep := false
	hasIncluded := false
	for _, p := range got {
		if filepath.Base(p) == "keep.txt" {
			hasKeep = true
		}
		if filepath.Base(p) == "included.txt" {
			hasIncluded = true
		}
		if filepath.Base(filepath.Dir(p)) == ".git" {
			t.Errorf("should not include file under .git: %s", p)
		}
	}
	if !hasKeep || !hasIncluded {
		t.Errorf("missing expected paths; got %v", got)
	}
}

func TestWalkDirFunc_EmptyRoot(t *testing.T) {
	dir := t.TempDir()
	paths := make(chan string, 1)
	walk := WalkDirFunc([]string{}, paths)
	go func() {
		_ = filepath.WalkDir(dir, walk)
		close(paths)
	}()

	var count int
	for range paths {
		count++
	}
	if count != 0 {
		t.Errorf("empty dir should yield 0 paths, got %d", count)
	}
}

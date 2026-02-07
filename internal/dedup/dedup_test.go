package dedup

import (
	"testing"
	"time"

	"kestrelwind/internal/model"
)

func TestPathDepth(t *testing.T) {
	tests := []struct {
		path string
		want int
	}{
		{"", 0},
		{"a", 0},
		{"a/b", 1},
		{"a/b/c", 2},
		{"/a", 1},
		{"/a/b", 2},
		{"a/b/c/d", 3},
	}

	for _, tt := range tests {
		got := pathDepth(tt.path)
		if got != tt.want {
			t.Errorf("pathDepth(%q) = %d, want %d", tt.path, got, tt.want)
		}
	}

	gotRoot := pathDepth("/")
	if gotRoot != 0 && gotRoot != 1 {
		t.Errorf("pathDepth(\"/\") = %d, expect 0 or 1 depending on platform", gotRoot)
	}
}

func TestPickFileToKeep_Shallowest(t *testing.T) {
	files := []model.FileInfo{
		{Path: "/deep/a/b/file1", Size: 1, Mtime: time.Now()},
		{Path: "/shallow/file2", Size: 1, Mtime: time.Now()},
		{Path: "/deep/a/file3", Size: 1, Mtime: time.Now()},
	}

	got := PickFileToKeep(files, model.KeepShallowest, false)
	if got.Path != "/shallow/file2" {
		t.Errorf("KeepShallowest: got path %q, want /shallow/file2", got.Path)
	}
}

func TestPickFileToKeep_ShallowestTieBreakLexical(t *testing.T) {
	files := []model.FileInfo{
		{Path: "a/z", Size: 1, Mtime: time.Now()},
		{Path: "a/b", Size: 1, Mtime: time.Now()},
	}

	got := PickFileToKeep(files, model.KeepShallowest, false)
	if got.Path != "a/b" {
		t.Errorf("shallowest tie-break: got %q, want a/b", got.Path)
	}
}

func TestPickFileToKeep_Lexical(t *testing.T) {
	files := []model.FileInfo{
		{Path: "zebra", Size: 1, Mtime: time.Now()},
		{Path: "alpha", Size: 1, Mtime: time.Now()},
		{Path: "beta", Size: 1, Mtime: time.Now()},
	}

	got := PickFileToKeep(files, model.KeepLexical, false)
	if got.Path != "alpha" {
		t.Errorf("KeepLexical: got %q, want alpha", got.Path)
	}
}

func TestPickFileToKeep_First(t *testing.T) {
	files := []model.FileInfo{
		{Path: "first", Size: 1, Mtime: time.Now()},
		{Path: "second", Size: 1, Mtime: time.Now()},
	}

	got := PickFileToKeep(files, model.KeepFirst, false)
	if got.Path != "first" {
		t.Errorf("KeepFirst: got %q, want first", got.Path)
	}
}

func TestPickFileToKeep_Newest(t *testing.T) {
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	mid := time.Date(2022, 6, 1, 0, 0, 0, 0, time.UTC)
	new := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	files := []model.FileInfo{
		{Path: "old", Size: 1, Mtime: old},
		{Path: "newest", Size: 1, Mtime: new},
		{Path: "mid", Size: 1, Mtime: mid},
	}

	got := PickFileToKeep(files, model.KeepNewest, false)
	if got.Path != "newest" {
		t.Errorf("KeepNewest: got %q, want newest", got.Path)
	}
}

func TestPickFileToKeep_Oldest(t *testing.T) {
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	mid := time.Date(2022, 6, 1, 0, 0, 0, 0, time.UTC)
	new := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	files := []model.FileInfo{
		{Path: "new", Size: 1, Mtime: new},
		{Path: "oldest", Size: 1, Mtime: old},
		{Path: "mid", Size: 1, Mtime: mid},
	}

	got := PickFileToKeep(files, model.KeepOldest, false)
	if got.Path != "oldest" {
		t.Errorf("KeepOldest: got %q, want oldest", got.Path)
	}
}

func TestPickFileToKeep_SingleFile(t *testing.T) {
	files := []model.FileInfo{
		{Path: "only", Size: 1, Mtime: time.Now()},
	}

	got := PickFileToKeep(files, model.KeepShallowest, false)
	if got.Path != "only" {
		t.Errorf("single file: got %q, want only", got.Path)
	}
}

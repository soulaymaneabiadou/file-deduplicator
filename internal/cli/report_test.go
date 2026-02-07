package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"kestrelwind/internal/model"
)

func TestPrintDuplicates_NoDuplicates(t *testing.T) {
	store := map[string][]model.FileInfo{
		"hash1": {{Path: "/a", Size: 1, Mtime: time.Now()}},
		"hash2": {{Path: "/b", Size: 2, Mtime: time.Now()}},
	}
	found, err := PrintDuplicates(store, "", false)
	if err != nil {
		t.Fatalf("PrintDuplicates: %v", err)
	}
	if found {
		t.Error("expected found=false when no duplicate groups")
	}
}

func TestPrintDuplicates_WithDuplicates_WritesToFile(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "report.txt")
	store := map[string][]model.FileInfo{
		"abc": {
			{Path: "/f1", Size: 100, Mtime: time.Now()},
			{Path: "/f2", Size: 100, Mtime: time.Now()},
		},
	}

	found, err := PrintDuplicates(store, outPath, false)
	if err != nil {
		t.Fatalf("PrintDuplicates: %v", err)
	}
	if !found {
		t.Error("expected found=true when duplicates exist")
	}

	content, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	if len(lines) != 2 {
		t.Errorf("report file should have 2 lines (one per file), got %d: %s", len(lines), content)
	}
	for _, line := range lines {
		if !strings.HasPrefix(line, "abc\t") {
			t.Errorf("line should start with hash and tab: %q", line)
		}
		if !strings.Contains(line, "/f1") && !strings.Contains(line, "/f2") {
			t.Errorf("line should contain path: %q", line)
		}
	}
}

func TestPrintDuplicates_NoReportWrittenMessageWhenOutputEmpty(t *testing.T) {
	// When output=="" and verbose=false, we must not print "Report written to"
	// (previously we did because IsTTY(io.Discard) is false).
	store := map[string][]model.FileInfo{
		"xyz": {
			{Path: "/a", Size: 1, Mtime: time.Now()},
			{Path: "/b", Size: 1, Mtime: time.Now()},
		},
	}

	oldStderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("Pipe: %v", err)
	}
	os.Stderr = w
	defer func() { os.Stderr = oldStderr }()

	_, _ = PrintDuplicates(store, "", false)

	w.Close()
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	stderr := buf.String()

	if strings.Contains(stderr, "Report written to") {
		t.Errorf("stderr must not contain 'Report written to' when output is empty; got: %s", stderr)
	}
}

func TestPrintDuplicates_ReportWrittenMessageWhenOutputSet(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "out.txt")
	store := map[string][]model.FileInfo{
		"h": {
			{Path: "/p", Size: 1, Mtime: time.Now()},
			{Path: "/q", Size: 1, Mtime: time.Now()},
		},
	}

	oldStderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("Pipe: %v", err)
	}
	os.Stderr = w
	defer func() { os.Stderr = oldStderr }()

	_, _ = PrintDuplicates(store, outPath, false)

	w.Close()
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	stderr := buf.String()

	if !strings.Contains(stderr, "Report written to ") {
		t.Errorf("stderr should contain 'Report written to' when output is set; got: %s", stderr)
	}
	if !strings.Contains(stderr, outPath) {
		t.Errorf("stderr should contain output path %q; got: %s", outPath, stderr)
	}
}

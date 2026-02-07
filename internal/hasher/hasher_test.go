package hasher

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHashFileContent_SameContentSameHash(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "a.txt")
	f2 := filepath.Join(dir, "b.txt")
	content := []byte("identical content")
	if err := os.WriteFile(f1, content, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, content, 0644); err != nil {
		t.Fatal(err)
	}

	file1, err := os.Open(f1)
	if err != nil {
		t.Fatal(err)
	}
	h1, err := hashFileContent(file1)
	file1.Close()
	if err != nil {
		t.Fatal(err)
	}

	file2, err := os.Open(f2)
	if err != nil {
		t.Fatal(err)
	}
	h2, err := hashFileContent(file2)
	file2.Close()
	if err != nil {
		t.Fatal(err)
	}

	if h1 != h2 {
		t.Errorf("same content produced different hashes: %q vs %q", h1, h2)
	}
}

func TestHashFileContent_DifferentContentDifferentHash(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "a.txt")
	f2 := filepath.Join(dir, "b.txt")
	if err := os.WriteFile(f1, []byte("content A"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte("content B"), 0644); err != nil {
		t.Fatal(err)
	}

	file1, err := os.Open(f1)
	if err != nil {
		t.Fatal(err)
	}
	h1, err := hashFileContent(file1)
	file1.Close()
	if err != nil {
		t.Fatal(err)
	}

	file2, err := os.Open(f2)
	if err != nil {
		t.Fatal(err)
	}
	h2, err := hashFileContent(file2)
	file2.Close()
	if err != nil {
		t.Fatal(err)
	}

	if h1 == h2 {
		t.Errorf("different content produced same hash: %q", h1)
	}
}

func TestHashFileContent_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(f, nil, 0644); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(f)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	hash, err := hashFileContent(file)
	if err != nil {
		t.Fatal(err)
	}
	expected := "d41d8cd98f00b204e9800998ecf8427e"
	if hash != expected {
		t.Errorf("empty file hash = %q, want %q", hash, expected)
	}
}

func TestHashFileContent_Deterministic(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "x.txt")
	if err := os.WriteFile(f, []byte("deterministic"), 0644); err != nil {
		t.Fatal(err)
	}
	file1, err := os.Open(f)
	if err != nil {
		t.Fatal(err)
	}
	h1, err := hashFileContent(file1)
	file1.Close()
	if err != nil {
		t.Fatal(err)
	}
	file2, err := os.Open(f)
	if err != nil {
		t.Fatal(err)
	}
	h2, err := hashFileContent(file2)
	file2.Close()
	if err != nil {
		t.Fatal(err)
	}
	if h1 != h2 {
		t.Errorf("two reads of same file: %q vs %q", h1, h2)
	}
}

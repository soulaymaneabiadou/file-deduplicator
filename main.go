package main

import (
	"crypto/md5"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

type FileInfo struct {
	size int64
	path string
}

// stores hashes with all of the duplicated files found
var store = map[string][]FileInfo{}
var filesProcessed int

func main() {
	// bench := StartBenchmark()

	rootPath := "./testdir"
	ignoreDirs := []string{".git"}

	err := filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			fmt.Printf("Error accessing path %q: %v\n", path, err)
			return err
		}

		if d.IsDir() && slices.Contains(ignoreDirs, d.Name()) {
			fmt.Println("skipping ignored directory", d.Name())
			return fs.SkipDir
		}

		if !d.IsDir() {
			createFileInfo(path)
		}

		return nil
	})

	if err != nil {
		fmt.Printf("Error walking the directory tree: %v\n", err)
	}

	// bench.EndBenchmark(filesProcessed)
	print(store)
}

func createFileInfo(path string) {
	contentHash, err := hashFileContent(path)
	if err != nil {
		fmt.Println("error while creating file info", err)
		return
	}

	fileStats, err := os.Stat(path)
	if err != nil {
		fmt.Println("error while reading file stats", err)
		return
	}

	fileInfo := FileInfo{
		size: fileStats.Size(),
		path: path,
	}

	store[contentHash] = append(store[contentHash], fileInfo)
	filesProcessed++
}

func hashFileName(name string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(name)))
}

func hashFileContent(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		fmt.Println("error opening file", err)
		return "", err
	}
	defer file.Close()

	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		fmt.Println("error hashing file content", err)
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

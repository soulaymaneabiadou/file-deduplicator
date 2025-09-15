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
	size        int64
	path        string
	contentHash string
	name        string
	nameHash    string
}

// stores the file name and its related info
var store = map[string]FileInfo{}
var filesProcessed int

func main() {
	// generating fake files to test with
	// if err := generateTestFiles("testdata", 10000); err != nil {
	// 	fmt.Println("Error generating test files:", err)
	// 	return
	// }
	bench := StartBenchmark()

	rootPath := "."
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

	bench.EndBenchmark(filesProcessed)
	// print(store)
}

func createFileInfo(path string) {
	contentHash, err := hashFileContent(path)
	if err != nil {
		fmt.Println("error while creating file info", err)
		return
	}

	fileInfo, err := os.Stat(path)
	if err != nil {
		fmt.Println("error while reading file stats", err)
		return
	}

	data, exists := store[contentHash]
	if exists {
		fmt.Println("duplicate file:", path, "existing path:", data.path)
		return
	}

	val := FileInfo{
		size:        fileInfo.Size(),
		name:        fileInfo.Name(),
		path:        path,
		nameHash:    hashFileName(fileInfo.Name()),
		contentHash: contentHash,
	}

	store[contentHash] = val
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

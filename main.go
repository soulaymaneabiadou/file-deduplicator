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
	name        string
	path        string
	nameHash    string
	contentHash string
}

// stores the file name and its related info
var store = map[string]FileInfo{}

func main() {
	rootPath := "."
	ignoreDirs := []string{".git"}

	err := filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			fmt.Printf("Error accessing path %q: %v\n", path, err)
			return err
		}

		if d.IsDir() && slices.Contains(ignoreDirs, d.Name()) {
			return fs.SkipDir
		}

		if !d.IsDir() {
			key := hashFileContent(path)
			val := createFileInfo(path)

			data, exists := store[key]
			if exists {
				fmt.Println("Duplicate:", path, "existing path:", data.path)
			} else {
				store[key] = val
			}
		}

		return nil
	})

	if err != nil {
		fmt.Printf("Error walking the directory tree: %v\n", err)
	}

	// print(store)
}

func createFileInfo(path string) FileInfo {
	info, err := os.Stat(path)
	if err != nil {
		fmt.Println("Error:", err)
		return FileInfo{}
	}

	return FileInfo{
		size:        info.Size(),
		name:        info.Name(),
		path:        path,
		nameHash:    hashFileName(info.Name()),
		contentHash: hashFileContent(path),
	}
}

func hashFileName(name string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(name)))
}

func hashFileContent(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()

	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return ""
	}

	return fmt.Sprintf("%x", hash.Sum(nil))
}

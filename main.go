package main

import (
	"crypto/md5"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

type FileInfo struct {
	size int64
	path string
}

type Result struct {
	hash string
	info FileInfo
	err  error
}

func main() {
	bench := StartBenchmark()

	const rootPath = "."
	const maxWorkers = 16
	const chanLength = 100
	var ignoreDirs = []string{".git"}

	// a channel to contain the paths for found files by walking a dir
	var paths = make(chan string, chanLength)
	// a channel to contain the results by a worker
	var results = make(chan Result, chanLength)
	// stores hashes with all of the duplicated files found
	var store = map[string][]FileInfo{}
	var filesProcessed int

	// worker pool to hash files for us
	var wg sync.WaitGroup
	for i := 0; i < maxWorkers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for path := range paths {
				createFileInfo(id, path, results)
			}
		}(i)
	}

	// producer: walks files and fills the paths channel
	go func() {
		_ = filepath.WalkDir(rootPath, walkDirFunc(ignoreDirs, paths))

		// closing the channel tells the workers we are done collecting files
		close(paths)
	}()

	// cleanup
	go func() {
		wg.Wait()
		// we close the results channel as all workers are done
		close(results)
	}()

	// we collect all results and fill the store
	for res := range results {
		if res.err != nil {
			fmt.Println("worker error:", res.err)
			continue
		}

		store[res.hash] = append(store[res.hash], res.info)
		filesProcessed++
	}

	printDuplicates(store)
	bench.EndBenchmark(filesProcessed)
}

func walkDirFunc(ignoreDirs []string, paths chan<- string) fs.WalkDirFunc {
	return func(path string, d fs.DirEntry, err error) error {
		// only log errors and not return them so we do not break the run
		if err != nil {
			fmt.Printf("error accessing path %q: %v\n", path, err)
			return nil
		}

		// skip ignored directories
		if d.IsDir() && slices.Contains(ignoreDirs, d.Name()) {
			fmt.Println("skipping ignored directory", d.Name())
			return fs.SkipDir
		}

		if !d.IsDir() {
			paths <- path
		}

		return nil
	}
}

func createFileInfo(id int, path string, results chan<- Result) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	contentHash, err := hashFileContent(file)
	if err != nil {
		results <- Result{err: fmt.Errorf("worker %d: error while hashing file content: %w", id, err)}
		return
	}

	fileStats, err := file.Stat()
	if err != nil {
		results <- Result{err: fmt.Errorf("worker %d: error while getting file stats: %w", id, err)}
		return
	}

	fileInfo := FileInfo{
		size: fileStats.Size(),
		path: path,
	}

	results <- Result{hash: contentHash, info: fileInfo}
}

func hashFileContent(file *os.File) (string, error) {
	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

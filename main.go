package main

import (
	"crypto/md5"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

	var maxWorkers = flag.Int("workers", 16, "the number of concurrent workers to process files")
	var rootPath = flag.String("path", ".", "the root directory to scan")
	var ignoreDirsStr = flag.String("ignore", ".git", "a comma-separated list of directories to ignore")
	var chanLength = flag.Int("queue-size", 100, "the number of concurrent workers to process files")
	var output string
	flag.StringVar(&output, "o", "", "write results to a file instead of stdout")

	flag.Usage = func() {
		printUsage()
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	var ignoreDirs = strings.Split(*ignoreDirsStr, ",")
	for i := range ignoreDirs {
		ignoreDirs[i] = strings.TrimSpace(ignoreDirs[i])
	}
	// a channel to contain the paths for found files by walking a dir
	var paths = make(chan string, *chanLength)
	// a channel to contain the results by a worker
	var results = make(chan Result, *chanLength)
	// stores hashes with all of the duplicated files found
	var store = map[string][]FileInfo{}
	var filesProcessed int

	// print nice formatted info before starting to work
	printHeader(*rootPath, output, ignoreDirs, *maxWorkers, *chanLength)

	stopSpinner := make(chan struct{})
	go startSpinner("Scanning for duplicate files...", stopSpinner)

	// worker pool to hash files for us
	var wg sync.WaitGroup
	for i := 0; i < *maxWorkers; i++ {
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
		_ = filepath.WalkDir(*rootPath, walkDirFunc(ignoreDirs, paths))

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

	close(stopSpinner)

	_, err := printDuplicates(store, output)
	if err != nil {
		fmt.Printf("could not print duplicates: %v\n", err)
	}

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

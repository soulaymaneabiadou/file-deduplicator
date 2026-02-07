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
	"time"
)

type FileInfo struct {
	size  int64
	path  string
	mtime time.Time
}

type Result struct {
	hash string
	info FileInfo
	err  error
}

func main() {
	// generateTestFiles()
	bench := StartBenchmark()

	var maxWorkers = flag.Int("workers", 16, "the number of concurrent workers to process files")
	var rootPath = flag.String("path", ".", "the root directory to scan")
	var ignoreDirsStr = flag.String("ignore", ".git", "a comma-separated list of directories to ignore")
	var chanLength = flag.Int("queue-size", 100, "the buffer size for file queue")
	var deleteDups = flag.Bool("delete", false, "delete all of the duplicates found while keeping the first file only")
	var dryRun = flag.Bool("dry-run", false, "display the would be deleted files (works only if --delete flag is set)")
	var output = flag.String("o", "", "write results to a file instead of stdout")
	var keep = flag.String("keep", "shallowest", "the strategy to decide what file to keep, possible values: shallowest, first, lexical, newest, oldest")
	var verbose = flag.Bool("verbose", false, "show detailed duplicate and deletion logs; without this, only summary info is printed (ignored if -o is set)")

	flag.Usage = func() {
		printUsage()
		fmt.Fprintln(os.Stderr, "Options:")
		flag.PrintDefaults()
	}

	flag.Parse()

	// validation
	if *keep != "" && (*keep != "shallowest" && *keep != "first" && *keep != "lexical" && *keep != "newest" && *keep != "oldest") {
		fmt.Fprintf(os.Stderr, "%sInvalid `--keep` value, only supported values: shallowest, first, lexical, newest, oldest%s\n", red, reset)
		os.Exit(1)
	}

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
	var storeMutex sync.Mutex

	// print nice formatted info before starting to work
	printHeader(*rootPath, *output, ignoreDirs, *maxWorkers, *chanLength)

	// print this line after the header so it is nicely ordered
	if *dryRun && !*deleteDups {
		fmt.Fprintf(os.Stderr, "\n%s--dry-run has no effect without --delete%s\n\n", yellow, reset)
	}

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
			fmt.Fprintf(os.Stderr, "worker error: %v\n", res.err)
			continue
		}

		storeMutex.Lock()
		store[res.hash] = append(store[res.hash], res.info)
		storeMutex.Unlock()
		filesProcessed++
	}

	close(stopSpinner)

	foundDups, err := printDuplicates(store, *output, *verbose)
	if err != nil {
		fmt.Fprintf(os.Stderr, "could not print duplicates: %v\n", err)
	}

	if *deleteDups && foundDups {
		msg := ""
		if !*dryRun {
			msg = fmt.Sprintf("%sDeleting duplicate files (keeping %s)...%s", red, *keep, reset)
		} else {
			msg = fmt.Sprintf("\n")
		}

		delSpinner := make(chan struct{})
		go startSpinner(msg, delSpinner)

		deletedCount, deletedSize, err := deleteDuplicates(store, *dryRun, *keep, *verbose)

		close(delSpinner)

		if err != nil {
			fmt.Fprintf(os.Stderr, "could not delete duplicates: %v\n", err)
		} else if deletedCount > 0 {
			if !*dryRun {
				fmt.Fprintf(os.Stderr, "\n%sDeleted %d duplicate files, saving %s.%s\n", green, deletedCount, formatSize(deletedSize), reset)
			} else {
				fmt.Fprintf(os.Stderr, "%sDry run complete: %d files would be deleted, saving %s.%s\n", green, deletedCount, formatSize(deletedSize), reset)
			}
		}
	}

	bench.EndBenchmark(filesProcessed)
}

func walkDirFunc(ignoreDirs []string, paths chan<- string) fs.WalkDirFunc {
	return func(path string, d fs.DirEntry, err error) error {
		// only log errors and not return them so we do not break the run
		if err != nil {
			fmt.Fprintf(os.Stderr, "walker: error accessing path %q: %v\n", path, err)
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
		results <- Result{err: fmt.Errorf("worker %d: error while opening file %s: %w", id, path, err)}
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
		size:  fileStats.Size(),
		path:  path,
		mtime: fileStats.ModTime(),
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

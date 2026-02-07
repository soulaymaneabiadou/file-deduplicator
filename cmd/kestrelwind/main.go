package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"kestrelwind/internal/cli"
	"kestrelwind/internal/dedup"
	"kestrelwind/internal/hasher"
	"kestrelwind/internal/model"
	"kestrelwind/internal/scanner"
)

func main() {
	bench := cli.StartBenchmark()

	maxWorkers := flag.Int("workers", 16, "the number of concurrent workers to process files")
	rootPath := flag.String("path", ".", "the root directory to scan")
	ignoreDirsStr := flag.String("ignore", ".git", "a comma-separated list of directories to ignore")
	chanLength := flag.Int("queue-size", 100, "the buffer size for file queue")
	deleteDups := flag.Bool("delete", false, "delete all of the duplicates found while keeping the first file only")
	dryRun := flag.Bool("dry-run", false, "display the would be deleted files (works only if --delete flag is set)")
	output := flag.String("o", "", "write results to a file instead of stdout")
	keep := flag.String("keep", string(model.KeepShallowest), "the strategy to decide what file to keep, possible values: "+strings.Join(model.ValidStrategyStrings(), ", "))
	verbose := flag.Bool("verbose", false, "show detailed duplicate and deletion logs; without this, only summary info is printed (ignored if -o is set)")

	flag.Usage = func() {
		cli.PrintUsage()
		fmt.Fprintln(os.Stderr, "Options:")
		flag.PrintDefaults()
	}

	flag.Parse()

	if *keep != "" && !model.ValidStrategy(*keep) {
		fmt.Fprintf(os.Stderr, "%sInvalid `--keep` value, only supported values: %s%s\n", cli.Red, strings.Join(model.ValidStrategyStrings(), ", "), cli.Reset)
		os.Exit(1)
	}

	ignoreDirs := strings.Split(*ignoreDirsStr, ",")
	for i := range ignoreDirs {
		ignoreDirs[i] = strings.TrimSpace(ignoreDirs[i])
	}

	paths := make(chan string, *chanLength)
	results := make(chan model.Result, *chanLength)
	store := map[string][]model.FileInfo{}
	var filesProcessed int
	var storeMutex sync.Mutex

	cli.PrintHeader(*rootPath, *output, ignoreDirs, *maxWorkers, *chanLength)

	if *dryRun && !*deleteDups {
		fmt.Fprintf(os.Stderr, "\n%s--dry-run has no effect without --delete%s\n\n", cli.Yellow, cli.Reset)
	}

	stopSpinner := make(chan struct{})
	go cli.StartSpinner("Scanning for duplicate files...", stopSpinner)

	var wg sync.WaitGroup
	for i := 0; i < *maxWorkers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for path := range paths {
				hasher.ProcessFile(id, path, results)
			}
		}(i)
	}

	go func() {
		_ = filepath.WalkDir(*rootPath, scanner.WalkDirFunc(ignoreDirs, paths))
		close(paths)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for res := range results {
		if res.Err != nil {
			fmt.Fprintf(os.Stderr, "worker error: %v\n", res.Err)
			continue
		}
		storeMutex.Lock()
		store[res.Hash] = append(store[res.Hash], res.Info)
		storeMutex.Unlock()
		filesProcessed++
	}

	close(stopSpinner)

	foundDups, err := cli.PrintDuplicates(store, *output, *verbose)
	if err != nil {
		fmt.Fprintf(os.Stderr, "could not print duplicates: %v\n", err)
	}

	if *deleteDups && foundDups {
		msg := "\n"
		if !*dryRun {
			msg = fmt.Sprintf("%sDeleting duplicate files (keeping %s)...%s", cli.Red, *keep, cli.Reset)
		}
		delSpinner := make(chan struct{})
		go cli.StartSpinner(msg, delSpinner)

		deletedCount, deletedSize, err := dedup.DeleteDuplicates(store, *dryRun, *keep, *verbose)
		close(delSpinner)

		if err != nil {
			fmt.Fprintf(os.Stderr, "could not delete duplicates: %v\n", err)
		} else if deletedCount > 0 {
			if *dryRun {
				fmt.Fprintf(os.Stderr, "%sDry run complete: %d files would be deleted, saving %s.%s\n", cli.Green, deletedCount, cli.FormatSize(deletedSize), cli.Reset)
			} else {
				fmt.Fprintf(os.Stderr, "\n%sDeleted %d duplicate files, saving %s.%s\n", cli.Green, deletedCount, cli.FormatSize(deletedSize), cli.Reset)
			}
		}
	}

	bench.EndBenchmark(filesProcessed)
}

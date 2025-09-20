package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

const (
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	blue   = "\033[34m"
	reset  = "\033[0m"
)

const header = `
██████╗ ███████╗██████╗ ██╗   ██╗██████╗ 
██╔══██╗██╔════╝██╔══██╗██║   ██║██╔══██╗
██║  ██║█████╗  ██║  ██║██║   ██║██████╔╝
██║  ██║██╔══╝  ██║  ██║██║   ██║██╔═══╝ 
██████╔╝███████╗██████╔╝╚██████╔╝██║     
╚═════╝ ╚══════╝╚═════╝  ╚═════╝ ╚═╝
`

func formatSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%dB", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}

func isTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		// not a file AND not terminal(stdout)
		return false
	}

	return f.Fd() == os.Stdout.Fd() || f.Fd() == os.Stderr.Fd()
}

func startSpinner(msg string, done <-chan struct{}) {
	frames := []rune{'⠋', '⠙', '⠹', '⠸', '⠼', '⠴', '⠦', '⠧', '⠇', '⠏'}
	i := 0
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			fmt.Printf("\r%s %c", msg, frames[i])
			i = (i + 1) % len(frames)
		}
	}
}

// printHeader prints ASCII art and configuration info
func printHeader(rootPath string, output string, ignoreDirs []string, maxWorkers, queueSize int) {
	if output == "" {
		output = "Stdout"
	}

	fmt.Println(header)
	fmt.Fprintf(os.Stderr, "%sRoot path:%s %s\n", blue, reset, rootPath)
	fmt.Fprintf(os.Stderr, "%sIgnored dirs:%s %v\n", yellow, reset, ignoreDirs)
	fmt.Fprintf(os.Stderr, "%sWorkers:%s %d\n", green, reset, maxWorkers)
	fmt.Fprintf(os.Stderr, "%sQueue size:%s %d\n", green, reset, queueSize)
	fmt.Fprintf(os.Stderr, "%sOutput:%s %s\n", red, reset, output)
}

func printUsage() {
	fmt.Fprintf(os.Stderr, header+"\n")
	fmt.Fprintf(os.Stderr, "Find duplicate files within a given directory.\n\n")
	fmt.Fprintf(os.Stderr, "Usage: dedup [options]\n\n")
}

func printDuplicates(m map[string][]FileInfo, output string) (bool, error) {
	// Collect keys for duplicates only
	keys := make([]string, 0, len(m))
	for k, files := range m {
		if len(files) > 1 {
			keys = append(keys, k)
		}
	}

	// this line just adds some separation for the output.
	fmt.Println()

	// If there are no duplicates to be reported, return early
	if len(keys) == 0 {
		fmt.Printf("%sNo duplicates found.%s\n", green, reset)
		return false, nil
	}
	sort.Strings(keys)

	var w io.Writer = os.Stdout
	if output != "" {
		f, err := os.Create(output)
		if err != nil {
			return true, fmt.Errorf("could not create output file: %w\n", err)
		}
		defer f.Close()
		w = f
	}

	var totalFiles = 0
	var totalSize int64 = 0
	isTerminal := isTTY(w)

	for _, hash := range keys {
		files := m[hash]

		totalFiles += len(files)
		for _, f := range files {
			totalSize += f.size
			size := fmt.Sprintf("%d", f.size)
			if isTerminal {
				size = formatSize(f.size)
			}
			fmt.Fprintf(w, "%s\t%s\t%s\n", hash, size, f.path)
		}

		if isTerminal {
			fmt.Fprintln(w)
		}
	}

	if !isTerminal {
		fmt.Fprintf(os.Stderr, "Report written to %s\n", output)
	}

	fmt.Printf("Found %d duplicated files totalling %s.\n", totalFiles, formatSize(totalSize))
	return true, nil
}

func deleteDuplicates(store map[string][]FileInfo, dryRun bool) (int, int64, error) {
	var deletedCount int
	var deletedSize int64
	var errs []string

	for _, files := range store {
		if len(files) <= 1 {
			continue
		}

		keep := pickFileToKeep(files)

		for _, f := range files {
			if f.path == keep.path {
				continue
			}

			deletedCount++
			deletedSize += f.size

			if dryRun {
				fmt.Printf("%s%s would be deleted.%s\n", yellow, f.path, reset)
				continue
			}

			if err := os.Remove(f.path); err != nil {
				errs = append(errs, fmt.Sprintf("%s: %v", f.path, err))
			}
		}
	}

	if dryRun {
		fmt.Println()
	}

	var err error = nil
	if len(errs) > 0 {
		err = fmt.Errorf("%sfailed to delete %d file(s):\n%s%s", red, len(errs), strings.Join(errs, "\n"), reset)
	}

	return deletedCount, deletedSize, err
}

func pickFileToKeep(files []FileInfo) FileInfo {
	keep := files[0]
	for _, f := range files[1:] {
		if pathDepth(f.path) < pathDepth(keep.path) {
			keep = f
		}
	}
	return keep
}

func pathDepth(p string) int {
	return strings.Count(filepath.Clean(p), string(os.PathSeparator))
}

func generateTestFiles() error {
	dir := "testdata"
	total := 10000

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// 20% duplicates → group files into "unique buckets"
	uniqueCount := int(float64(total) * 0.8)

	// 30% large files
	largeCount := int(float64(total) * 0.3)

	for i := 0; i < total; i++ {
		// pick content group (duplicates every uniqueCount)
		group := i % uniqueCount
		var data []byte
		var path string

		if i < largeCount {
			// large file (~10 MB)
			data = make([]byte, 10*1024*1024) // 10 MB zeroed content
			copy(data[:20], []byte(fmt.Sprintf("Large file group %d", group)))
			path = fmt.Sprintf("%s/large_%d.dat", dir, i)
		} else {
			// small file
			data = []byte(fmt.Sprintf("Small file group %d\n", group))
			path = fmt.Sprintf("%s/small_%d.txt", dir, i)
		}

		if err := os.WriteFile(path, data, 0644); err != nil {
			return err
		}
	}

	return nil
}

type Benchmark struct {
	start time.Time
}

func StartBenchmark() Benchmark {
	return Benchmark{start: time.Now()}
}

func (b Benchmark) EndBenchmark(processed int) {
	elapsed := time.Since(b.start)
	fmt.Printf("Processed %d files in %s (%.2f files/sec).\n",
		processed, elapsed, float64(processed)/elapsed.Seconds())

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("Memory in use: %.2f MB.\n", float64(m.Alloc)/1024/1024)
}

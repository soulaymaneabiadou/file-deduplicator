package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"sort"
	"time"
)

func printDuplicates(m map[string][]FileInfo, output string) {
	// Collect keys for duplicates only
	keys := make([]string, 0, len(m))
	for k, files := range m {
		if len(files) > 1 {
			keys = append(keys, k)
		}
	}

	// If there are no duplicates to be reported, return early
	if len(keys) == 0 {
		fmt.Println("No duplicates found.")
		return
	}
	sort.Strings(keys)

	var w io.Writer = os.Stdout
	if output != "" {
		f, err := os.Create(output)
		if err != nil {
			fmt.Printf("could not create output file: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		w = f
	}

	isTerminal := isTTY(w)

	for _, hash := range keys {
		files := m[hash]

		for _, f := range files {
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

	if isTerminal {
		var totalFiles = 0
		var totalSize int64 = 0

		for _, k := range keys {
			for _, f := range m[k] {
				totalFiles++
				totalSize += f.size
			}
		}

		fmt.Fprintf(w, "Found %d duplicated files totalling %s.\n", totalFiles, formatSize(totalSize))
	} else {
		fmt.Fprintf(os.Stderr, "Report written to %s\n", output)
	}
}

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

func generateTestFiles(dir string, total int) error {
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

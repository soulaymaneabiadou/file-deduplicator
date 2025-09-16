package main

import (
	"fmt"
	"os"
	"runtime"
	"sort"
	"time"
)

func printDuplicates(m map[string][]FileInfo) {
	// Collect keys and sort them
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	dupGroups := 0
	totalDupFiles := 0
	var totalSize int64 = 0

	// Print only duplicates
	for _, k := range keys {
		files := m[k]
		if len(files) > 1 {
			dupGroups++
			totalDupFiles += len(files)
			fmt.Println(k)
			for _, f := range files {
				totalSize += f.size
				fmt.Printf("    %s (%s)\n", f.path, formatSize(f.size))
			}
			fmt.Println()
		}
	}

	fmt.Printf("Found %d duplicated files totalling %s)\n", totalDupFiles, formatSize(totalSize))
}

func formatSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB",
		float64(size)/float64(div), "KMGTPE"[exp])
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
	fmt.Printf("Processed %d files in %s (%.2f files/sec)\n",
		processed, elapsed, float64(processed)/elapsed.Seconds())

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("Memory in use: %.2f MB\n", float64(m.Alloc)/1024/1024)
}

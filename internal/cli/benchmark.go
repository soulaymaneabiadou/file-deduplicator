package cli

import (
	"fmt"
	"os"
	"runtime"
	"time"
)


// Benchmark tracks elapsed time for reporting at the end of a run.
type Benchmark struct {
	start time.Time
}

// StartBenchmark returns a new Benchmark started at the current time.
func StartBenchmark() Benchmark {
	return Benchmark{start: time.Now()}
}

// EndBenchmark prints elapsed time, file count, throughput, and memory use to stderr.
func (b Benchmark) EndBenchmark(processed int) {
	elapsed := time.Since(b.start)
	rate := 0.0
	if elapsed > 0 {
		rate = float64(processed) / elapsed.Seconds()
	}
	fmt.Fprintf(os.Stderr, "Processed %d files in %s (%.2f files/sec).\n", processed, elapsed, rate)

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Fprintf(os.Stderr, "Memory in use: %.2f MB.\n", float64(m.Alloc)/1024/1024)
}

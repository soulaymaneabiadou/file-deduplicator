package cli

import (
	"fmt"
	"io"
	"os"
	"sort"

	"kestrelwind/internal/model"
)

// PrintHeader prints the banner and configuration to stderr.
func PrintHeader(rootPath string, output string, ignoreDirs []string, maxWorkers, queueSize int) {
	if output == "" {
		output = "Stdout"
	}
	fmt.Fprint(os.Stderr, Header)
	fmt.Fprintf(os.Stderr, "%sRoot path:%s %s\n", Blue, Reset, rootPath)
	fmt.Fprintf(os.Stderr, "%sIgnored dirs:%s %v\n", Yellow, Reset, ignoreDirs)
	fmt.Fprintf(os.Stderr, "%sWorkers:%s %d\n", Green, Reset, maxWorkers)
	fmt.Fprintf(os.Stderr, "%sQueue size:%s %d\n", Green, Reset, queueSize)
	fmt.Fprintf(os.Stderr, "%sOutput:%s %s\n", Red, Reset, output)
}

// PrintUsage prints the banner and usage text to stderr.
func PrintUsage() {
	fmt.Fprint(os.Stderr, Header)
	fmt.Fprint(os.Stderr, "Find duplicate files within a given directory.\n\n")
	fmt.Fprint(os.Stderr, "Usage: kestrelwind [options]\n\n")
	fmt.Fprint(os.Stderr, "Symlinks are not followed.\n\n")
}

// PrintDuplicates writes duplicate groups from m to output (or stdout if verbose and no output path).
// Returns true if any duplicates were found.
func PrintDuplicates(m map[string][]model.FileInfo, output string, verbose bool) (bool, error) {
	keys := make([]string, 0, len(m))
	for k, files := range m {
		if len(files) > 1 {
			keys = append(keys, k)
		}
	}

	fmt.Fprintln(os.Stderr)

	if len(keys) == 0 {
		fmt.Fprintf(os.Stderr, "%sNo duplicates found.%s\n", Green, Reset)
		return false, nil
	}
	sort.Strings(keys)

	var w io.Writer = io.Discard
	if output != "" {
		f, err := os.Create(output)
		if err != nil {
			return true, fmt.Errorf("could not create output file: %w", err)
		}
		defer f.Close()
		w = f
	} else if verbose {
		w = os.Stdout
	}

	var totalFiles int
	var totalSize int64
	isTerminal := IsTTY(w)

	for _, hash := range keys {
		files := m[hash]
		totalFiles += len(files)
		for _, f := range files {
			totalSize += f.Size
			size := fmt.Sprintf("%d", f.Size)
			if isTerminal {
				size = FormatSize(f.Size)
			}
			fmt.Fprintf(w, "%s\t%s\t%s\n", hash, size, f.Path)
		}
		if isTerminal {
			fmt.Fprintln(w)
		}
	}

	if output != "" {
		fmt.Fprintf(os.Stderr, "Report written to %s\n", output)
	}

	fmt.Fprintf(os.Stderr, "Found %d duplicated files totaling %s.\n", totalFiles, FormatSize(totalSize))
	return true, nil
}

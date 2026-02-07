package scanner

import (
	"fmt"
	"io/fs"
	"os"
	"slices"
)

// WalkDirFunc returns a fs.WalkDirFunc that sends regular file paths to paths
// and skips directories whose names are in ignoreDirs.
func WalkDirFunc(ignoreDirs []string, paths chan<- string) fs.WalkDirFunc {
	return func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			fmt.Fprintf(os.Stderr, "walker: error accessing path %q: %v\n", path, err)
			return nil
		}
		if d.IsDir() && slices.Contains(ignoreDirs, d.Name()) {
			return fs.SkipDir
		}
		if !d.IsDir() {
			paths <- path
		}
		return nil
	}
}

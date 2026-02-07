package dedup

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"kestrelwind/internal/model"
)

// DeleteDuplicates removes duplicate files from the store according to keep strategy.
// If dryRun is true, no files are removed. Returns count and total size of deleted (or would-be deleted) files.
func DeleteDuplicates(store map[string][]model.FileInfo, dryRun bool, keep string, verbose bool) (int, int64, error) {
	var deletedCount int
	var deletedSize int64
	var errs []string

	for _, files := range store {
		if len(files) <= 1 {
			continue
		}

		toKeep := PickFileToKeep(files, model.KeepStrategy(keep), verbose)

		for _, f := range files {
			if f.Path == toKeep.Path {
				continue
			}

			deletedCount++
			deletedSize += f.Size

			if dryRun {
				if verbose {
					fmt.Fprintf(os.Stderr, "%s would be deleted.\n", f.Path)
				}
				continue
			}

			if err := os.Remove(f.Path); err != nil {
				errs = append(errs, fmt.Sprintf("%s: %v", f.Path, err))
			}
		}
	}

	if dryRun && verbose {
		fmt.Fprintln(os.Stderr)
	}

	var err error
	if len(errs) > 0 {
		err = fmt.Errorf("failed to delete %d file(s):\n%s", len(errs), strings.Join(errs, "\n"))
	}

	return deletedCount, deletedSize, err
}

// PickFileToKeep returns the single file to keep from files according to strategy.
func PickFileToKeep(files []model.FileInfo, strategy model.KeepStrategy, verbose bool) model.FileInfo {
	kept := files[0]
	strat := ""

	for _, f := range files[1:] {
		switch strategy {
		case model.KeepShallowest:
			k := pathDepth(kept.Path)
			n := pathDepth(f.Path)
			if n < k || (n == k && f.Path < kept.Path) {
				kept = f
			}
			strat = "shallowest path"
		case model.KeepLexical:
			if f.Path < kept.Path {
				kept = f
			}
			strat = "alphabetically first path"
		case model.KeepFirst:
			strat = "first file found"
		case model.KeepNewest:
			if f.Mtime.After(kept.Mtime) {
				kept = f
			}
			strat = "newest based on mtime"
		case model.KeepOldest:
			if f.Mtime.Before(kept.Mtime) {
				kept = f
			}
			strat = "oldest based on mtime"
		}
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Keeping %s (%s)\n", kept.Path, strat)
	}

	return kept
}

func pathDepth(p string) int {
	return strings.Count(filepath.Clean(p), string(os.PathSeparator))
}

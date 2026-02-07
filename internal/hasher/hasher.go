package hasher

import (
	"crypto/md5"
	"fmt"
	"io"
	"os"

	"kestrelwind/internal/model"
)

// ProcessFile opens path, hashes its content, and sends a Result on results.
// Used by worker goroutines; sends an error Result on failure.
func ProcessFile(id int, path string, results chan<- model.Result) {
	file, err := os.Open(path)
	if err != nil {
		results <- model.Result{Err: fmt.Errorf("worker %d: error while opening file %s: %w", id, path, err)}
		return
	}
	defer file.Close()

	contentHash, err := hashFileContent(file)
	if err != nil {
		results <- model.Result{Err: fmt.Errorf("worker %d: error while hashing file content: %w", id, err)}
		return
	}

	fileStats, err := file.Stat()
	if err != nil {
		results <- model.Result{Err: fmt.Errorf("worker %d: error while getting file stats: %w", id, err)}
		return
	}

	fileInfo := model.FileInfo{
		Size:  fileStats.Size(),
		Path:  path,
		Mtime: fileStats.ModTime(),
	}

	results <- model.Result{Hash: contentHash, Info: fileInfo}
}

// hashFileContent returns the MD5 hash of file's contents as a hex string.
func hashFileContent(file *os.File) (string, error) {
	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

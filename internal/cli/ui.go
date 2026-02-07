package cli

import (
	"fmt"
	"io"
	"os"
	"time"
)

// ANSI color codes for stderr output.
const (
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Reset  = "\033[0m"
)

// Header is the ASCII banner printed at startup and in usage.
const Header = `
██╗  ██╗███████╗███████╗████████╗██████╗ ███████╗██╗     ██╗    ██╗██╗███╗   ██╗██████╗ 
██║ ██╔╝██╔════╝██╔════╝╚══██╔══╝██╔══██╗██╔════╝██║     ██║    ██║██║████╗  ██║██╔══██╗
█████╔╝ █████╗  ███████╗   ██║   ██████╔╝█████╗  ██║     ██║ █╗ ██║██║██╔██╗ ██║██║  ██║
██╔═██╗ ██╔══╝  ╚════██║   ██║   ██╔══██╗██╔══╝  ██║     ██║███╗██║██║██║╚██╗██║██║  ██║
██║  ██╗███████╗███████║   ██║   ██║  ██║███████╗███████╗╚███╔███╔╝██║██║ ╚████║██████╔╝
╚═╝  ╚═╝╚══════╝╚══════╝   ╚═╝   ╚═╝  ╚═╝╚══════╝╚══════╝ ╚══╝╚══╝ ╚═╝╚═╝  ╚═══╝╚═════╝ 
`

// FormatSize formats size in bytes as a human-readable string (e.g. "1.0 MB").
func FormatSize(size int64) string {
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

// IsTTY reports whether w is stdout or stderr (for terminal detection).
func IsTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	return f.Fd() == os.Stdout.Fd() || f.Fd() == os.Stderr.Fd()
}

// StartSpinner runs an animated spinner on stderr until done is closed.
func StartSpinner(msg string, done <-chan struct{}) {
	frames := []rune{'⠋', '⠙', '⠹', '⠸', '⠼', '⠴', '⠦', '⠧', '⠇', '⠏'}
	i := 0
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			fmt.Fprintf(os.Stderr, "\r%s %c", msg, frames[i])
			i = (i + 1) % len(frames)
		}
	}
}

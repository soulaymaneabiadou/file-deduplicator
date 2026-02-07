# KESTRELWIND

A tool to deduplicate files and clean up disk space.

It scans a root directory (default: `.`) recursively and identifies duplicate files based on their content hashes. After scanning, it can delete duplicates while keeping one copy of each file. The file to keep can be specified using the `--keep` flag.

The tool can output results to a file or stdout, providing a list of duplicates and summary/benchmarking info.

# Features

- Recursively scans directories for duplicate files

- Supports customizable file-keeping strategy (`--keep`)

- Delete duplicates safely with `--delete`

- Output results to stdout or a file (`-o`)

- Verbose and quiet modes (`--verbose`)

# Usage

```sh
# Build the binary
go build -o kestrelwind ./cmd/kestrelwind

# Dry-run deletion, keep files based on lexical order, verbose output, write results to file
go run ./cmd/kestrelwind -path="./testdups" --delete --keep=lexical --dry-run --verbose -o="testout.txt"

# Or run the built binary
./kestrelwind -path="./testdups" --delete --keep=lexical --dry-run --verbose -o="testout.txt"

# Display help
go run ./cmd/kestrelwind -h
```


# Tips & Notes

- Dry-run first: Always use `--dry-run` before actually deleting files to ensure the right files are kept.

- Keep strategy: Options for `--keep` could include `lexical` (keep the first alphabetically), `shallowest` (keep the file with the shortest path), `first` (keep the first file found).

- Output file: Use `-o` to save results for auditing or logging purposes.

- Verbose mode: Shows info on scanned files and deleted ones; useful for monitoring large scans.

- Performance: For large datasets, adjust `--workers` and `--queue-size` to control concurrency.

## Development
> Tools, libs & frameworks used to build the project

This tool was built using the Go std library only

## License

[MIT License](https://opensource.org/license/mit)

## Contribution

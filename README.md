# KESTRELWIND

A tool to deduplicate files and clean up disk space.

It takes a root directory(default `.`) and scans it recursively to find duplicate files using content hashes, once done it can delete all of the duplicates while keeping one file which can be set using the `--keep` flag.

It can route output data into a file or stdout so users can get the list of duplicate files.

Users can specify whether or not to print to stdout using the `--verbose` flag to keep terminal output to a minimum, which includes just some header info and the summary and benchmarking info by default.

Example:

```sh
go run . -path="./testdups" --delete --keep=lexical --dry-run --verbose -o="testout.txt"

go run . -h
```

## Development
> Tools, libs & frameworks used to build the project

This tool was built using the Go std library only

## License

[MIT License](https://opensource.org/license/mit)

## Contribution

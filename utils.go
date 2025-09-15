package main

import (
	"fmt"
	"sort"
)

func print(m map[string]FileInfo) {
	// Collect keys and sort them
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Print each key-value pair
	for _, k := range keys {
		fmt.Printf("%s: %+v\n", k, m[k])
	}
}

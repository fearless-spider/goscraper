package main

import (
	"encoding/json"
	"os"
	"sort"
)

// writeJSONReport takes the map of crawled pages, sorts them by URL,
// and writes the resulting array to a JSON file.
func writeJSONReport(pages map[string]PageData, filename string) error {
	// Sort the map keys for deterministic output
	keys := make([]string, 0, len(pages))
	for k := range pages {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build a []PageData slice in sorted order
	sorted := make([]PageData, 0, len(keys))
	for _, k := range keys {
		sorted = append(sorted, pages[k])
	}

	// Marshal with indent
	data, err := json.MarshalIndent(sorted, "", "  ")
	if err != nil {
		return err
	}

	// Write to disk
	return os.WriteFile(filename, data, 0o644)
}

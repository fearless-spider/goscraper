package main

import (
	"strings"
)

func normalizeURL(inputURL string) (string, error) {
	normalized := inputURL
	if strings.HasPrefix(normalized, "https://") {
		normalized = strings.TrimPrefix(normalized, "https://")
	} else if strings.HasPrefix(normalized, "http://") {
		normalized = strings.TrimPrefix(normalized, "http://")
	}
	if strings.HasSuffix(normalized, "/") {
		normalized = strings.TrimSuffix(normalized, "/")
	}
	return normalized, nil
}

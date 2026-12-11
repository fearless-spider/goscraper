package main

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"sync"
)

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	}
	if len(args) > 3 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}
	baseURLStr := args[0]
	maxPages := 1000 // Default value
	maxConcurrency := 10

	if len(args) >= 2 {
		if val, err := strconv.Atoi(args[1]); err == nil {
			maxConcurrency = val
		}
	}

	if len(args) >= 3 {
		if val, err := strconv.Atoi(args[2]); err == nil {
			maxPages = val
		}
	}
	fmt.Printf("starting crawl of: %s\n", baseURLStr)
	baseURL, err := url.Parse(baseURLStr)
	if err != nil {
		fmt.Printf("Error parsing baseURL: %v\n", err)
		os.Exit(1)
	}

	// Initialize the shared configuration
	cfg := &config{
		pages:              make(map[string]PageData),
		baseURL:            baseURL,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, maxConcurrency),
		wg:                 &sync.WaitGroup{},
		maxPages:           maxPages,
	}

	// Start the recursive crawl
	cfg.crawlPage(baseURLStr)

	// Wait for all crawlers to finish
	cfg.wg.Wait()

	// Generate JSON report
	if err := writeJSONReport(cfg.pages, "report.json"); err != nil {
		fmt.Printf("Error writing JSON report: %v\n", err)
	}

	fmt.Printf("\nFinal crawl results:\n")
	cfg.mu.Lock()
	for url, data := range cfg.pages {
		fmt.Printf("%s: Heading: %s, Paragraph: %s\n", url, data.Heading, data.FirstParagraph)
	}
	cfg.mu.Unlock()
}

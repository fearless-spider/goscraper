package main

import (
	"fmt"
	"net/url"
	"os"
	"sync"
)

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	}
	if len(args) > 1 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}
	baseURLStr := args[0]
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
		concurrencyControl: make(chan struct{}, 10), // Limit to 10 concurrent requests
		wg:                 &sync.WaitGroup{},
	}

	// Start the recursive crawl
	cfg.crawlPage(baseURLStr)

	// Wait for all crawlers to finish
	cfg.wg.Wait()

	fmt.Printf("\nFinal crawl results:\n")
	cfg.mu.Lock()
	for url, data := range cfg.pages {
		fmt.Printf("%s: Heading: %s, Paragraph: %s\n", url, data.Heading, data.FirstParagraph)
	}
	cfg.mu.Unlock()
}

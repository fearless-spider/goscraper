package main

import (
	"fmt"
	"net/url"
	"sync"
)

type config struct {
	pages              map[string]PageData
	baseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg                 *sync.WaitGroup
	maxPages           int
}

// crawlPage uses concurrency and recursion to traverse a website.
func (cfg *config) crawlPage(rawCurrentURL string) {
	cfg.mu.Lock()
	if len(cfg.pages) >= cfg.maxPages {
		cfg.mu.Unlock()
		return
	}
	cfg.mu.Unlock()

	current, err := url.Parse(rawCurrentURL)
	if err != nil {
		return
	}

	// Make sure the rawCurrentURL is on the same domain as the rawBaseURL.
	if current.Host != cfg.baseURL.Host {
		return
	}

	// Get a normalized version of the rawCurrentURL.
	normalized, err := normalizeURL(rawCurrentURL)
	if err != nil {
		return
	}

	cfg.mu.Lock()
	if _, ok := cfg.pages[normalized]; ok {
		cfg.mu.Unlock()
		return
	}
	// Mark as "started" with a placeholder to ensure "at most once" fetch.
	cfg.pages[normalized] = PageData{URL: normalized}
	cfg.mu.Unlock()

	// Acquire concurrency token.
	cfg.concurrencyControl <- struct{}{}

	success := false
	defer func() {
		<-cfg.concurrencyControl
		if !success {
			cfg.mu.Lock()
			delete(cfg.pages, normalized)
			cfg.mu.Unlock()
		}
	}()

	fmt.Printf("Crawling: %s\n", rawCurrentURL)
	html, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error fetching %s: %v\n", rawCurrentURL, err)
		return
	}

	data := extractPageData(html, rawCurrentURL)
	data.URL = normalized // Ensure the URL field in PageData is normalized

	cfg.mu.Lock()
	cfg.pages[normalized] = data
	cfg.mu.Unlock()
	success = true

	// Recursively crawl each URL on the page.
	for _, link := range data.OutgoingLinks {
		cfg.wg.Add(1)
		go func(l string) {
			defer cfg.wg.Done()
			cfg.crawlPage(l)
		}(link)
	}
}

package main

import (
	"fmt"
	"net/url"
)

// crawlPage uses recursion to traverse a website.
func crawlPage(rawBaseURL, rawCurrentURL string, pages map[string]int) {
	base, err := url.Parse(rawBaseURL)
	if err != nil {
		return
	}
	current, err := url.Parse(rawCurrentURL)
	if err != nil {
		return
	}

	// Make sure the rawCurrentURL is on the same domain as the rawBaseURL.
	if current.Host != base.Host {
		return
	}

	// Get a normalized version of the rawCurrentURL.
	normalized, err := normalizeURL(rawCurrentURL)
	if err != nil {
		return
	}

	// If the pages map already has an entry for the normalized version, increment and be done.
	if count, ok := pages[normalized]; ok {
		pages[normalized] = count + 1
		return
	}

	// Otherwise, add an entry to the pages map.
	pages[normalized] = 1

	// Get the HTML from the current URL.
	fmt.Printf("Crawling: %s\n", rawCurrentURL)
	html, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error fetching %s: %v\n", rawCurrentURL, err)
		return
	}

	// Get all the URLs from the response body HTML.
	baseURLObj, _ := url.Parse(rawBaseURL)
	links, err := getURLsFromHTML(html, baseURLObj)
	if err != nil {
		return
	}

	// Recursively crawl each URL on the page.
	for _, link := range links {
		crawlPage(rawBaseURL, link, pages)
	}
}

package main

import (
	"fmt"
	"os"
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
	baseURL := args[0]
	fmt.Printf("starting crawl of: %s\n", baseURL)
	pages := make(map[string]int)
	crawlPage(baseURL, baseURL, pages)
	// Print the final results
	fmt.Printf("\nFinal crawl results:\n")
	for url, count := range pages {
		fmt.Printf("%s: %d\n", url, count)
	}
}

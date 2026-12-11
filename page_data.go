package main

import (
	"net/url"
)

type PageData struct {
	URL            string   `json:"url"`
	Heading        string   `json:"heading"`
	FirstParagraph string   `json:"first_paragraph"`
	OutgoingLinks  []string `json:"outgoing_links"`
	ImageURLs      []string `json:"image_urls"`
}

func extractPageData(html, pageURL string) PageData {
	baseURL, _ := url.Parse(pageURL)
	heading := getHeadingFromHTML(html)
	firstParagraph := getFirstParagraphFromHTML(html)
	links, _ := getURLsFromHTML(html, baseURL)
	images, _ := getImagesFromHTML(html, baseURL)
	return PageData{
		URL:            pageURL,
		Heading:        heading,
		FirstParagraph: firstParagraph,
		OutgoingLinks:  links,
		ImageURLs:      images,
	}
}

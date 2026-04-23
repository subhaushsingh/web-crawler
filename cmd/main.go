package main

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	nethtml "golang.org/x/net/html"
)

func extractLinks(n *nethtml.Node, base *url.URL) []string {
	var links []string

	var f func(*nethtml.Node)
	f = func(n *nethtml.Node) {
		if n.Type == nethtml.ElementNode && n.Data == "a" {
			for _, attr := range n.Attr {
				if attr.Key == "href" {

					link, err := url.Parse(attr.Val)
					if err != nil {
						continue
					}

					abs := base.ResolveReference(link)

					if abs.Scheme != "http" && abs.Scheme != "https" {
						continue
					}

					links = append(links, abs.String())
				}
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}

	f(n)
	return links
}

func visitURL(urlQueue []string, visited map[string]bool) {

	for len(urlQueue) > 0 {

		
		current := urlQueue[0]
		urlQueue = urlQueue[1:]

		if visited[current] {
			continue
		}
		visited[current] = true

		fmt.Printf("Visited (%d): %s\n", len(visited), current)

		resp, err := http.Get(current)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		doc, err := nethtml.Parse(resp.Body)
		resp.Body.Close()
		if err != nil {
			fmt.Println("Parse error:", err)
			continue
		}

		baseURL, _ := url.Parse(current)

		links := extractLinks(doc, baseURL)

		for _, linkStr := range links {

			linkURL, err := url.Parse(linkStr)
			if err != nil {
				continue
			}

			
			if baseURL.Host != linkURL.Host {
				continue
			}

			if !visited[linkStr] {
				urlQueue = append(urlQueue, linkStr)
			}
		}

		
		if len(visited) >= 50 {
			fmt.Println("Limit reached. Stopping...")
			return
		}

		
		time.Sleep(300 * time.Millisecond)
	}
}

func main() {
	urlQueue := []string{
		"https://en.wikipedia.org/wiki/Web_crawler",
		"https://news.ycombinator.com/",
		"https://quotes.toscrape.com",
		"https://books.toscrape.com",
	}

	visited := make(map[string]bool)

	visitURL(urlQueue, visited)
}
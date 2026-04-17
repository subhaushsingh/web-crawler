package main

import (
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"

	"golang.org/x/net/html"
)

func visitURL(urlQueue []string, visited map[string]bool) {
	for len(urlQueue) > 0 {
		current := urlQueue[0]
		urlQueue := urlQueue[1:]

		if visited[current] == true {
			continue
		}
		visited[current] = true
		resp, err := http.Get(current)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}
		doc, err := html.Parse
		resp.Body.Close()
		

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

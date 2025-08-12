package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

func getHTML(rawURL string) (string, error) {
	resp, err := http.Get(rawURL)
	if err != nil {
		return "", err
	}

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("Error status code received %d\n", resp.StatusCode)
	}

	if len(resp.Header["content-type"]) == 1 && resp.Header["content-type"][0] != "text/html" {
		return "", fmt.Errorf("non text/html content type - %d\n", resp.Header["content-type"])
	}

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

func normalizeURL(s string) (string, error) {
	url, err := url.Parse(s)
	if err != nil {
		return "", err
	}
	return url.Hostname() + url.Path, nil
}

func getURLsFromHTML(htmlBody, rawBaseURL string) ([]string, error) {
	node, err := html.Parse(strings.NewReader(htmlBody))
	if err != nil {
		return []string{}, err
	}

	links := []string{}
	recurseTree(node, rawBaseURL, &links)

	return links, nil
}

func recurseTree(node *html.Node, rawBaseURL string, links *[]string) {
	if node == nil {
		return
	}

	if node.Type == html.ElementNode && node.Data == "a" {
		for _, attr := range node.Attr {
			if attr.Key == "href" {
				if attr.Val[0] == '/' {
					*links = append(*links, rawBaseURL+attr.Val[1:])
				} else {
					*links = append(*links, attr.Val)
				}
				break
			}
		}
	}

	for child := range node.ChildNodes() {
		recurseTree(child, rawBaseURL, links)
	}
}

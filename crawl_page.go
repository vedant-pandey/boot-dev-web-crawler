package main

import (
	"fmt"
	"net/url"
)

func (cfg *config) crawlPage(rawCurrentURL string) {
	cfg.concCtrl <- struct{}{}
	defer func() {
		<-cfg.concCtrl
		cfg.wg.Done()
	}()

	if len(cfg.pages) >= cfg.maxPages {
		fmt.Printf("Skipping crawling this url - %s\n", rawCurrentURL)
		return
	}

	fmt.Printf("Crawling this url - %s\n", rawCurrentURL)

	curUrl, err := url.Parse(rawCurrentURL)
	if err != nil {
		return
	}

	if curUrl.Host != cfg.baseURL.Host {
		return
	}

	normCurUrl, err := normalizeURL(rawCurrentURL)
	if err != nil {
		return
	}

	if _, ok := cfg.pages[normCurUrl]; ok {
		cfg.pages[normCurUrl]++
		return
	}

	cfg.pages[normCurUrl] = 1

	html, err := getHTML(rawCurrentURL)
	if err != nil {
		return
	}

	urls, err := getURLsFromHTML(html, rawCurrentURL)
	if err != nil {
		return
	}

	for _, url := range urls {
		cfg.wg.Add(1)
		go cfg.crawlPage(url)
	}
}

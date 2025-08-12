package main

import (
	"fmt"
	"net/url"
	"sync"
)

type config struct {
	pages    map[string]int
	maxPages int
	baseURL  *url.URL
	mutex    *sync.Mutex
	concCtrl chan struct{}
	wg       *sync.WaitGroup
}

func (cfg *config) addPageVisit(normalizedURL string) bool {
	cfg.mutex.Lock()
	defer cfg.mutex.Unlock()

	if _, visited := cfg.pages[normalizedURL]; visited {
		cfg.pages[normalizedURL]++
		return false
	}

	cfg.pages[normalizedURL] = 1
	return true
}

func configure(rawBaseURL string, maxConcurrency, maxPages int) (*config, error) {
	baseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		return nil, fmt.Errorf("couldnt parse base URL: %v", err)
	}

	return &config{
		pages:    make(map[string]int),
		maxPages: maxPages,
		baseURL:  baseURL,
		mutex:    &sync.Mutex{},
		concCtrl: make(chan struct{}, maxConcurrency),
		wg:       &sync.WaitGroup{},
	}, nil
}

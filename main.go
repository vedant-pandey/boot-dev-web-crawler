package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	const expectedArgs = 4

	if len(os.Args) < expectedArgs {
		log.Fatalf("Missing arguments\n")
	}

	if len(os.Args) > expectedArgs {
		log.Fatalf("Too many arguments\n")
	}

	rawBaseURL := os.Args[1]
	maxPages, err := strconv.Atoi(os.Args[2])
	maxConc, err := strconv.Atoi(os.Args[3])

	cfg, err := configure(rawBaseURL, maxConc, maxPages)
	if err != nil {
		log.Fatalf("Error -- configure: %v", err)
	}

	fmt.Printf("starting crawl of: %s\n", rawBaseURL)

	cfg.wg.Add(1)
	go cfg.crawlPage(rawBaseURL)
	cfg.wg.Wait()

	printReport(cfg.pages, rawBaseURL)
}

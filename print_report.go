package main

import "fmt"

func printReport(pages map[string]int, baseUrl string) {
	fmt.Printf(`
=============================
REPORT for %s
=============================
`, baseUrl)
	for url, count := range pages {
		fmt.Printf("Found %d internal links to %s\n", count, url)
	}
}

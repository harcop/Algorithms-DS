package leetcode

import "sync"

// LeetCode #1242 - Web Crawler Multithreaded
//
// Each unseen same-host page is fetched on its own goroutine, and the crawl ends when every started fetch has finished.
func crawlMultithreaded(startUrl string, htmlParser HtmlParser) []string {
	host := urlHostname(startUrl)
	var mu sync.Mutex
	seen := map[string]bool{startUrl: true}
	var wait sync.WaitGroup
	var visit func(string)
	visit = func(url string) {
		defer wait.Done()
		for _, next := range htmlParser.GetUrls(url) {
			if urlHostname(next) != host {
				continue
			}
			mu.Lock()
			if seen[next] {
				mu.Unlock()
				continue
			}
			seen[next] = true
			mu.Unlock()
			wait.Add(1)
			go visit(next)
		}
	}
	wait.Add(1)
	go visit(startUrl)
	wait.Wait()
	answer := make([]string, 0, len(seen))
	for url := range seen {
		answer = append(answer, url)
	}
	return answer
}

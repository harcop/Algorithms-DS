package leetcode

import "strings"

// HtmlParser returns the links found on a page.
type HtmlParser interface {
	GetUrls(url string) []string
}

// LeetCode #1236 - Web Crawler
//
// A search from the start page follows every unseen link that stays on the same hostname.
func crawl(startUrl string, htmlParser HtmlParser) []string {
	host := urlHostname(startUrl)
	seen := map[string]bool{startUrl: true}
	queue := []string{startUrl}
	for len(queue) > 0 {
		url := queue[0]
		queue = queue[1:]
		for _, next := range htmlParser.GetUrls(url) {
			if seen[next] || urlHostname(next) != host {
				continue
			}
			seen[next] = true
			queue = append(queue, next)
		}
	}
	answer := make([]string, 0, len(seen))
	for url := range seen {
		answer = append(answer, url)
	}
	return answer
}

func urlHostname(url string) string {
	rest := strings.TrimPrefix(url, "http://")
	if i := strings.IndexByte(rest, '/'); i >= 0 {
		return rest[:i]
	}
	return rest
}

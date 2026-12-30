package leetcode

import "testing"

type mapHtmlParser struct {
	links map[string][]string
}

func (p mapHtmlParser) GetUrls(url string) []string {
	return p.links[url]
}

func yahooParser() mapHtmlParser {
	return mapHtmlParser{links: map[string][]string{
		"http://news.yahoo.com":              {"http://news.yahoo.com/us"},
		"http://news.yahoo.com/news":         {},
		"http://news.yahoo.com/news/topics/": {"http://news.yahoo.com", "http://news.yahoo.com/news"},
		"http://news.google.com":             {"http://news.yahoo.com/news/topics/", "http://news.yahoo.com/news", "http://news.google.com"},
		"http://news.yahoo.com/us":           {},
	}}
}

func TestCrawlExamples(t *testing.T) {
	parser := yahooParser()
	got := crawl("http://news.yahoo.com/news/topics/", parser)
	want := []string{
		"http://news.yahoo.com",
		"http://news.yahoo.com/news",
		"http://news.yahoo.com/news/topics/",
		"http://news.yahoo.com/us",
	}
	if !sameStrings(got, want) {
		t.Fatalf("crawl() = %v, want %v", got, want)
	}
	got = crawl("http://news.google.com", parser)
	if !sameStrings(got, []string{"http://news.google.com"}) {
		t.Fatalf("crawl() = %v, want [http://news.google.com]", got)
	}
}

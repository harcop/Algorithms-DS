package leetcode

import "testing"

func TestCrawlMultithreadedExamples(t *testing.T) {
	parser := yahooParser()
	got := crawlMultithreaded("http://news.yahoo.com/news/topics/", parser)
	want := []string{
		"http://news.yahoo.com",
		"http://news.yahoo.com/news",
		"http://news.yahoo.com/news/topics/",
		"http://news.yahoo.com/us",
	}
	if !sameStrings(got, want) {
		t.Fatalf("crawlMultithreaded() = %v, want %v", got, want)
	}
	got = crawlMultithreaded("http://news.google.com", parser)
	if !sameStrings(got, []string{"http://news.google.com"}) {
		t.Fatalf("crawlMultithreaded() = %v, want [http://news.google.com]", got)
	}
}

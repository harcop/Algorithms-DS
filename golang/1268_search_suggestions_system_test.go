package leetcode

import "testing"

func TestSuggestedProductsExamples(t *testing.T) {
	got := suggestedProducts([]string{"mobile", "mouse", "moneypot", "monitor", "mousepad"}, "mouse")
	want := [][]string{
		{"mobile", "moneypot", "monitor"},
		{"mobile", "moneypot", "monitor"},
		{"mouse", "mousepad"},
		{"mouse", "mousepad"},
		{"mouse", "mousepad"},
	}
	if !sameStringGrid(got, want) {
		t.Fatalf("suggestedProducts() = %v", got)
	}
	got = suggestedProducts([]string{"havana"}, "havana")
	want = [][]string{{"havana"}, {"havana"}, {"havana"}, {"havana"}, {"havana"}, {"havana"}}
	if !sameStringGrid(got, want) {
		t.Fatalf("suggestedProducts() = %v", got)
	}
}

package leetcode

import "testing"

func TestLongestDupSubstringExamples(t *testing.T) {
	if got := longestDupSubstring("banana"); got != "ana" {
		t.Fatalf("longestDupSubstring() = %q, want ana", got)
	}
	if got := longestDupSubstring("abcd"); got != "" {
		t.Fatalf("longestDupSubstring() = %q, want empty", got)
	}
	if got := longestDupSubstring("aaaaa"); got != "aaaa" {
		t.Fatalf("longestDupSubstring() = %q, want aaaa", got)
	}
}

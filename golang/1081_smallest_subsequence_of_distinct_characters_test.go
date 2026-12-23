package leetcode

import "testing"

func TestSmallestSubsequenceExamples(t *testing.T) {
	if got := smallestSubsequence("bcabc"); got != "abc" {
		t.Fatalf("smallestSubsequence() = %q, want abc", got)
	}
	if got := smallestSubsequence("cbacdcbc"); got != "acdb" {
		t.Fatalf("smallestSubsequence() = %q, want acdb", got)
	}
}

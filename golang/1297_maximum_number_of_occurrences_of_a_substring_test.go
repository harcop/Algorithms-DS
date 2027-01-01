package leetcode

import "testing"

func TestMaxFreqExamples(t *testing.T) {
	if got := maxFreq("aababcaab", 2, 3, 4); got != 2 {
		t.Fatalf("maxFreq() = %d, want 2", got)
	}
	if got := maxFreq("aaaa", 1, 3, 3); got != 2 {
		t.Fatalf("maxFreq() = %d, want 2", got)
	}
}

package leetcode

import "testing"

func TestMaxEqualFreqExamples(t *testing.T) {
	if got := maxEqualFreq([]int{2, 2, 1, 1, 5, 3, 3, 5}); got != 7 {
		t.Fatalf("maxEqualFreq() = %d, want 7", got)
	}
	if got := maxEqualFreq([]int{1, 1, 1, 2, 2, 2, 3, 3, 3, 4, 4, 4, 5}); got != 13 {
		t.Fatalf("maxEqualFreq() = %d, want 13", got)
	}
}

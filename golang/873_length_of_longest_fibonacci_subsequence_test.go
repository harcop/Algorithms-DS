package leetcode

import "testing"

func TestLenLongestFibSubseqExamples(t *testing.T) {
	if got := lenLongestFibSubseq([]int{1, 2, 3, 4, 5, 6, 7, 8}); got != 5 {
		t.Fatalf("lenLongestFibSubseq() = %d, want 5", got)
	}
	if got := lenLongestFibSubseq([]int{1, 3, 7, 11, 12, 14, 18}); got != 3 {
		t.Fatalf("lenLongestFibSubseq() = %d, want 3", got)
	}
}

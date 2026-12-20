package leetcode

import "testing"

func TestMaxSumTwoNoOverlapExamples(t *testing.T) {
	if got := maxSumTwoNoOverlap([]int{0, 6, 5, 2, 2, 5, 1, 9, 4}, 1, 2); got != 20 {
		t.Fatalf("maxSumTwoNoOverlap() = %d, want 20", got)
	}
	if got := maxSumTwoNoOverlap([]int{3, 8, 1, 3, 2, 1, 8, 9, 0}, 3, 2); got != 29 {
		t.Fatalf("maxSumTwoNoOverlap() = %d, want 29", got)
	}
	if got := maxSumTwoNoOverlap([]int{2, 1, 5, 6, 0, 9, 5, 0, 3, 8}, 4, 3); got != 31 {
		t.Fatalf("maxSumTwoNoOverlap() = %d, want 31", got)
	}
}

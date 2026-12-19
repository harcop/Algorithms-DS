package leetcode

import "testing"

func TestLargestSumAfterKNegationsExamples(t *testing.T) {
	if got := largestSumAfterKNegations([]int{4, 2, 3}, 1); got != 5 {
		t.Fatalf("largestSumAfterKNegations() = %d, want 5", got)
	}
	if got := largestSumAfterKNegations([]int{3, -1, 0, 2}, 3); got != 6 {
		t.Fatalf("largestSumAfterKNegations() = %d, want 6", got)
	}
	if got := largestSumAfterKNegations([]int{2, -3, -1, 5, -4}, 2); got != 13 {
		t.Fatalf("largestSumAfterKNegations() = %d, want 13", got)
	}
}

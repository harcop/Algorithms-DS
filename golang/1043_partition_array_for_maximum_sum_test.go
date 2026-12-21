package leetcode

import "testing"

func TestMaxSumAfterPartitioningExamples(t *testing.T) {
	if got := maxSumAfterPartitioning([]int{1, 15, 7, 9, 2, 5, 10}, 3); got != 84 {
		t.Fatalf("maxSumAfterPartitioning() = %d, want 84", got)
	}
	if got := maxSumAfterPartitioning([]int{1, 4, 1, 5, 7, 3, 6, 1, 9, 9, 3}, 4); got != 83 {
		t.Fatalf("maxSumAfterPartitioning() = %d, want 83", got)
	}
	if got := maxSumAfterPartitioning([]int{1}, 1); got != 1 {
		t.Fatalf("maxSumAfterPartitioning() = %d, want 1", got)
	}
}

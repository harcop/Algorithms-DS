package leetcode

import "testing"

func TestShortestSubarrayExamples(t *testing.T) {
	if got := shortestSubarray([]int{1}, 1); got != 1 {
		t.Fatalf("shortestSubarray() = %d, want 1", got)
	}
	if got := shortestSubarray([]int{1, 2}, 4); got != -1 {
		t.Fatalf("shortestSubarray() = %d, want -1", got)
	}
	if got := shortestSubarray([]int{2, -1, 2}, 3); got != 3 {
		t.Fatalf("shortestSubarray() = %d, want 3", got)
	}
}

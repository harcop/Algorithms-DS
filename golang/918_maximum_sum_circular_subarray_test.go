package leetcode

import "testing"

func TestMaxSubarraySumCircularExamples(t *testing.T) {
	if got := maxSubarraySumCircular([]int{1, -2, 3, -2}); got != 3 {
		t.Fatalf("maxSubarraySumCircular() = %d, want 3", got)
	}
	if got := maxSubarraySumCircular([]int{5, -3, 5}); got != 10 {
		t.Fatalf("maxSubarraySumCircular() = %d, want 10", got)
	}
	if got := maxSubarraySumCircular([]int{-3, -2, -3}); got != -2 {
		t.Fatalf("maxSubarraySumCircular() = %d, want -2", got)
	}
}

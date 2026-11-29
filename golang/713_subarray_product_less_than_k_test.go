package leetcode

import "testing"

func TestNumSubarrayProductLessThanKExamples(t *testing.T) {
	if got := numSubarrayProductLessThanK([]int{10, 5, 2, 6}, 100); got != 8 {
		t.Fatalf("numSubarrayProductLessThanK() = %d, want 8", got)
	}
	if got := numSubarrayProductLessThanK([]int{1, 2, 3}, 0); got != 0 {
		t.Fatalf("numSubarrayProductLessThanK() = %d, want 0", got)
	}
	if got := numSubarrayProductLessThanK([]int{1, 0, 5}, 4); got != 5 {
		t.Fatalf("numSubarrayProductLessThanK() = %d, want 5", got)
	}
}

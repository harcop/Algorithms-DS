package leetcode

import "testing"

func TestSumSubarrayMinsExamples(t *testing.T) {
	if got := sumSubarrayMins([]int{3, 1, 2, 4}); got != 17 {
		t.Fatalf("sumSubarrayMins() = %d, want 17", got)
	}
	if got := sumSubarrayMins([]int{11, 81, 94, 43, 3}); got != 444 {
		t.Fatalf("sumSubarrayMins() = %d, want 444", got)
	}
}

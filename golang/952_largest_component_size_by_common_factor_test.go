package leetcode

import "testing"

func TestLargestComponentSizeExamples(t *testing.T) {
	if got := largestComponentSize([]int{4, 6, 15, 35}); got != 4 {
		t.Fatalf("largestComponentSize() = %d, want 4", got)
	}
	if got := largestComponentSize([]int{20, 50, 9, 63}); got != 2 {
		t.Fatalf("largestComponentSize() = %d, want 2", got)
	}
	if got := largestComponentSize([]int{2, 3, 6, 7, 4, 12, 21, 39}); got != 8 {
		t.Fatalf("largestComponentSize() = %d, want 8", got)
	}
}

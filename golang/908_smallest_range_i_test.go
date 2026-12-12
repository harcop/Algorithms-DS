package leetcode

import "testing"

func TestSmallestRangeIExamples(t *testing.T) {
	if got := smallestRangeI([]int{1}, 0); got != 0 {
		t.Fatalf("smallestRangeI() = %d, want 0", got)
	}
	if got := smallestRangeI([]int{0, 10}, 2); got != 6 {
		t.Fatalf("smallestRangeI() = %d, want 6", got)
	}
	if got := smallestRangeI([]int{1, 3, 6}, 3); got != 0 {
		t.Fatalf("smallestRangeI() = %d, want 0", got)
	}
}

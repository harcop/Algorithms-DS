package leetcode

import "testing"

func TestSmallestRangeIIExamples(t *testing.T) {
	if got := smallestRangeII([]int{1}, 0); got != 0 {
		t.Fatalf("smallestRangeII() = %d, want 0", got)
	}
	if got := smallestRangeII([]int{0, 10}, 2); got != 6 {
		t.Fatalf("smallestRangeII() = %d, want 6", got)
	}
	if got := smallestRangeII([]int{1, 3, 6}, 3); got != 3 {
		t.Fatalf("smallestRangeII() = %d, want 3", got)
	}
}

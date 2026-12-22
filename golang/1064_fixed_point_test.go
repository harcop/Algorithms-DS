package leetcode

import "testing"

func TestFixedPointExamples(t *testing.T) {
	if got := fixedPoint([]int{-10, -5, 0, 3, 7}); got != 3 {
		t.Fatalf("fixedPoint() = %d, want 3", got)
	}
	if got := fixedPoint([]int{0, 2, 5, 8, 17}); got != 0 {
		t.Fatalf("fixedPoint() = %d, want 0", got)
	}
	if got := fixedPoint([]int{-10, -5, 3, 4, 7, 9}); got != -1 {
		t.Fatalf("fixedPoint() = %d, want -1", got)
	}
}

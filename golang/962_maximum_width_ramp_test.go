package leetcode

import "testing"

func TestMaxWidthRampExamples(t *testing.T) {
	if got := maxWidthRamp([]int{6, 0, 8, 2, 1, 5}); got != 4 {
		t.Fatalf("maxWidthRamp() = %d, want 4", got)
	}
	if got := maxWidthRamp([]int{9, 8, 1, 0, 1, 9, 4, 0, 4, 1}); got != 7 {
		t.Fatalf("maxWidthRamp() = %d, want 7", got)
	}
}

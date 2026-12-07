package leetcode

import "testing"

func TestIsRectangleOverlapExamples(t *testing.T) {
	if !isRectangleOverlap([]int{0, 0, 2, 2}, []int{1, 1, 3, 3}) {
		t.Fatalf("isRectangleOverlap() = false, want true")
	}
	if isRectangleOverlap([]int{0, 0, 1, 1}, []int{1, 0, 2, 1}) {
		t.Fatalf("isRectangleOverlap() = true, want false")
	}
}

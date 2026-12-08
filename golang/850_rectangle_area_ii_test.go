package leetcode

import "testing"

func TestRectangleAreaExamples(t *testing.T) {
	rects := [][]int{{0, 0, 2, 2}, {1, 0, 2, 3}, {1, 0, 3, 1}}
	if got := rectangleArea(rects); got != 6 {
		t.Fatalf("rectangleArea() = %d, want 6", got)
	}
	rects = [][]int{{0, 0, 1000000000, 1000000000}}
	if got := rectangleArea(rects); got != 49 {
		t.Fatalf("rectangleArea() = %d, want 49", got)
	}
}

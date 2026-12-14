package leetcode

import "testing"

func TestMinAreaRectExamples(t *testing.T) {
	points := [][]int{{1, 1}, {1, 3}, {3, 1}, {3, 3}, {2, 2}}
	if got := minAreaRect(points); got != 4 {
		t.Fatalf("minAreaRect() = %d, want 4", got)
	}
	points = [][]int{{1, 1}, {1, 3}, {3, 1}, {3, 3}, {4, 1}, {4, 3}}
	if got := minAreaRect(points); got != 2 {
		t.Fatalf("minAreaRect() = %d, want 2", got)
	}
}

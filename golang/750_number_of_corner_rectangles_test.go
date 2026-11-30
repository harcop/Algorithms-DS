package leetcode

import "testing"

func TestCountCornerRectanglesExamples(t *testing.T) {
	grid := [][]int{
		{1, 0, 0, 1, 0},
		{0, 0, 1, 0, 1},
		{0, 0, 0, 1, 0},
		{1, 0, 1, 0, 1},
	}
	if got := countCornerRectangles(grid); got != 1 {
		t.Fatalf("countCornerRectangles() = %d, want 1", got)
	}
	full := [][]int{{1, 1, 1}, {1, 1, 1}, {1, 1, 1}}
	if got := countCornerRectangles(full); got != 9 {
		t.Fatalf("countCornerRectangles() = %d, want 9", got)
	}
}

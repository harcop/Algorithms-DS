package leetcode

import "testing"

func TestLargest1BorderedSquareExamples(t *testing.T) {
	if got := largest1BorderedSquare([][]int{{1, 1, 1}, {1, 0, 1}, {1, 1, 1}}); got != 9 {
		t.Fatalf("largest1BorderedSquare() = %d, want 9", got)
	}
	if got := largest1BorderedSquare([][]int{{1, 1, 0, 0}}); got != 1 {
		t.Fatalf("largest1BorderedSquare() = %d, want 1", got)
	}
}

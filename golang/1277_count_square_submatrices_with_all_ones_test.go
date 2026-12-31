package leetcode

import "testing"

func TestCountSquaresExamples(t *testing.T) {
	if got := countSquares([][]int{{0, 1, 1, 1}, {1, 1, 1, 1}, {0, 1, 1, 1}}); got != 15 {
		t.Fatalf("countSquares() = %d, want 15", got)
	}
	if got := countSquares([][]int{{1, 0, 1}, {1, 1, 0}, {1, 1, 0}}); got != 7 {
		t.Fatalf("countSquares() = %d, want 7", got)
	}
}

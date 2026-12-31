package leetcode

import "testing"

func TestOddCellsExamples(t *testing.T) {
	if got := oddCells(2, 3, [][]int{{0, 1}, {1, 1}}); got != 6 {
		t.Fatalf("oddCells() = %d, want 6", got)
	}
	if got := oddCells(2, 2, [][]int{{1, 1}, {0, 0}}); got != 0 {
		t.Fatalf("oddCells() = %d, want 0", got)
	}
}

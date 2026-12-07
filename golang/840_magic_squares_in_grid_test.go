package leetcode

import "testing"

func TestNumMagicSquaresInsideExamples(t *testing.T) {
	grid := [][]int{{4, 3, 8, 4}, {9, 5, 1, 9}, {2, 7, 6, 2}}
	if got := numMagicSquaresInside(grid); got != 1 {
		t.Fatalf("numMagicSquaresInside() = %d, want 1", got)
	}
	if got := numMagicSquaresInside([][]int{{8}}); got != 0 {
		t.Fatalf("numMagicSquaresInside() = %d, want 0", got)
	}
}

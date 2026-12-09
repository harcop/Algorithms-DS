package leetcode

import "testing"

func TestMatrixScoreExamples(t *testing.T) {
	grid := [][]int{{0, 0, 1, 1}, {1, 0, 1, 0}, {1, 1, 0, 0}}
	if got := matrixScore(grid); got != 39 {
		t.Fatalf("matrixScore() = %d, want 39", got)
	}
	if got := matrixScore([][]int{{0}}); got != 1 {
		t.Fatalf("matrixScore() = %d, want 1", got)
	}
}

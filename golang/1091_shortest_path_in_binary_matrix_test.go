package leetcode

import "testing"

func TestShortestPathBinaryMatrixExamples(t *testing.T) {
	if got := shortestPathBinaryMatrix([][]int{{0, 1}, {1, 0}}); got != 2 {
		t.Fatalf("shortestPathBinaryMatrix() = %d, want 2", got)
	}
	if got := shortestPathBinaryMatrix([][]int{{0, 0, 0}, {1, 1, 0}, {1, 1, 0}}); got != 4 {
		t.Fatalf("shortestPathBinaryMatrix() = %d, want 4", got)
	}
	if got := shortestPathBinaryMatrix([][]int{{1, 0, 0}, {1, 1, 0}, {1, 1, 0}}); got != -1 {
		t.Fatalf("shortestPathBinaryMatrix() = %d, want -1", got)
	}
}

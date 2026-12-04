package leetcode

import "testing"

func TestMovesToChessboardExamples(t *testing.T) {
	board := [][]int{{0, 1, 1, 0}, {0, 1, 1, 0}, {1, 0, 0, 1}, {1, 0, 0, 1}}
	if got := movesToChessboard(board); got != 2 {
		t.Fatalf("movesToChessboard() = %d, want 2", got)
	}
	if got := movesToChessboard([][]int{{0, 1}, {1, 0}}); got != 0 {
		t.Fatalf("movesToChessboard() = %d, want 0", got)
	}
	if got := movesToChessboard([][]int{{1, 0}, {1, 0}}); got != -1 {
		t.Fatalf("movesToChessboard() = %d, want -1", got)
	}
}

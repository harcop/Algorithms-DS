package leetcode

import "testing"

func TestNumRookCapturesExamples(t *testing.T) {
	board := rookBoard(
		"........",
		"...p....",
		"...R...p",
		"........",
		"........",
		"...p....",
		"........",
		"........",
	)
	if got := numRookCaptures(board); got != 3 {
		t.Fatalf("numRookCaptures() = %d, want 3", got)
	}
	board = rookBoard(
		"........",
		".ppppp..",
		".ppBpp..",
		".pBRBp..",
		".ppBpp..",
		".ppppp..",
		"........",
		"........",
	)
	if got := numRookCaptures(board); got != 0 {
		t.Fatalf("numRookCaptures() = %d, want 0", got)
	}
}

func rookBoard(rows ...string) [][]byte {
	board := make([][]byte, len(rows))
	for i, row := range rows {
		board[i] = []byte(row)
	}
	return board
}

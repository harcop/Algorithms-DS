package leetcode

import "testing"

func TestValidTicTacToeExamples(t *testing.T) {
	if validTicTacToe([]string{"O  ", "   ", "   "}) {
		t.Fatalf("validTicTacToe() = true, want false")
	}
	if validTicTacToe([]string{"XOX", " X ", "   "}) {
		t.Fatalf("validTicTacToe() = true, want false")
	}
	if !validTicTacToe([]string{"XOX", "O O", "XOX"}) {
		t.Fatalf("validTicTacToe() = false, want true")
	}
}

package leetcode

import "testing"

func TestTictactoeExamples(t *testing.T) {
	if got := tictactoe([][]int{{0, 0}, {2, 0}, {1, 1}, {2, 1}, {2, 2}}); got != "A" {
		t.Fatalf("tictactoe() = %q, want A", got)
	}
	if got := tictactoe([][]int{{0, 0}, {1, 1}, {0, 1}, {0, 2}, {1, 0}, {2, 0}}); got != "B" {
		t.Fatalf("tictactoe() = %q, want B", got)
	}
	if got := tictactoe([][]int{{0, 0}, {1, 1}, {2, 0}, {1, 0}, {1, 2}, {2, 1}, {0, 1}, {0, 2}, {2, 2}}); got != "Draw" {
		t.Fatalf("tictactoe() = %q, want Draw", got)
	}
}

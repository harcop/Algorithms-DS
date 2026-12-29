package leetcode

import "testing"

func TestMinimumMovesExamples(t *testing.T) {
	first := [][]int{
		{0, 0, 0, 0, 0, 1},
		{1, 1, 0, 0, 1, 0},
		{0, 0, 0, 0, 1, 1},
		{0, 0, 1, 0, 1, 0},
		{0, 1, 1, 0, 0, 0},
		{0, 1, 1, 0, 0, 0},
	}
	if got := minimumMoves(first); got != 11 {
		t.Fatalf("minimumMoves() = %d, want 11", got)
	}
	second := [][]int{
		{0, 0, 1, 1, 1, 1},
		{0, 0, 0, 0, 1, 1},
		{1, 1, 0, 0, 0, 1},
		{1, 1, 1, 0, 0, 1},
		{1, 1, 1, 0, 0, 1},
		{1, 1, 1, 0, 0, 0},
	}
	if got := minimumMoves(second); got != 9 {
		t.Fatalf("minimumMoves() = %d, want 9", got)
	}
	if got := minimumMoves([][]int{{0, 0}, {1, 0}}); got != -1 {
		t.Fatalf("minimumMoves() = %d, want -1", got)
	}
}

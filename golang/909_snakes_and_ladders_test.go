package leetcode

import "testing"

func TestSnakesAndLaddersExamples(t *testing.T) {
	board := [][]int{
		{-1, -1, -1, -1, -1, -1},
		{-1, -1, -1, -1, -1, -1},
		{-1, -1, -1, -1, -1, -1},
		{-1, 35, -1, -1, 13, -1},
		{-1, -1, -1, -1, -1, -1},
		{-1, 15, -1, -1, -1, -1},
	}
	if got := snakesAndLadders(board); got != 4 {
		t.Fatalf("snakesAndLadders() = %d, want 4", got)
	}
	board = [][]int{{-1, -1}, {-1, 3}}
	if got := snakesAndLadders(board); got != 1 {
		t.Fatalf("snakesAndLadders() = %d, want 1", got)
	}
}

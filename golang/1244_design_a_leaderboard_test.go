package leetcode

import "testing"

func TestLeaderboardExample(t *testing.T) {
	board := NewLeaderboard()
	board.AddScore(1, 73)
	board.AddScore(2, 56)
	board.AddScore(3, 39)
	board.AddScore(4, 51)
	board.AddScore(5, 4)
	if got := board.Top(1); got != 73 {
		t.Fatalf("Top(1) = %d, want 73", got)
	}
	board.Reset(1)
	board.Reset(2)
	board.AddScore(2, 51)
	if got := board.Top(3); got != 141 {
		t.Fatalf("Top(3) = %d, want 141", got)
	}
}

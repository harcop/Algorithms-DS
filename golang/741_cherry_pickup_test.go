package leetcode

import "testing"

func TestCherryPickupExamples(t *testing.T) {
	grid := [][]int{{0, 1, -1}, {1, 0, -1}, {1, 1, 1}}
	if got := cherryPickup(grid); got != 5 {
		t.Fatalf("cherryPickup() = %d, want 5", got)
	}
	blocked := [][]int{{1, 1, -1}, {1, -1, 1}, {-1, 1, 1}}
	if got := cherryPickup(blocked); got != 0 {
		t.Fatalf("cherryPickup() = %d, want 0", got)
	}
}

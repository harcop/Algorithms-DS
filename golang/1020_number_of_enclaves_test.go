package leetcode

import "testing"

func TestNumEnclavesExamples(t *testing.T) {
	grid := [][]int{{0, 0, 0, 0}, {1, 0, 1, 0}, {0, 1, 1, 0}, {0, 0, 0, 0}}
	if got := numEnclaves(grid); got != 3 {
		t.Fatalf("numEnclaves() = %d, want 3", got)
	}
	grid = [][]int{{0, 1, 1, 0}, {0, 0, 1, 0}, {0, 0, 1, 0}, {0, 0, 0, 0}}
	if got := numEnclaves(grid); got != 0 {
		t.Fatalf("numEnclaves() = %d, want 0", got)
	}
}

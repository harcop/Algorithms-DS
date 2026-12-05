package leetcode

import "testing"

func TestMaxIncreaseKeepingSkylineExample(t *testing.T) {
	grid := [][]int{{3, 0, 8, 4}, {2, 4, 5, 7}, {9, 2, 6, 3}, {0, 3, 1, 0}}
	if got := maxIncreaseKeepingSkyline(grid); got != 35 {
		t.Fatalf("maxIncreaseKeepingSkyline() = %d, want 35", got)
	}
}

package leetcode

import "testing"

func TestGetMaximumGoldExamples(t *testing.T) {
	if got := getMaximumGold([][]int{{0, 6, 0}, {5, 8, 7}, {0, 9, 0}}); got != 24 {
		t.Fatalf("getMaximumGold() = %d, want 24", got)
	}
	grid := [][]int{{1, 0, 7}, {2, 0, 6}, {3, 4, 5}, {0, 3, 0}, {9, 0, 20}}
	if got := getMaximumGold(grid); got != 28 {
		t.Fatalf("getMaximumGold() = %d, want 28", got)
	}
}

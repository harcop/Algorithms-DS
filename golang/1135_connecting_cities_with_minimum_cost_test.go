package leetcode

import "testing"

func TestMinimumCostExamples(t *testing.T) {
	if got := minimumCost(3, [][]int{{1, 2, 5}, {1, 3, 6}, {2, 3, 1}}); got != 6 {
		t.Fatalf("minimumCost() = %d, want 6", got)
	}
	if got := minimumCost(4, [][]int{{1, 2, 3}, {3, 4, 4}}); got != -1 {
		t.Fatalf("minimumCost() = %d, want -1", got)
	}
}

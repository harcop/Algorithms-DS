package leetcode

import "testing"

func TestMinCostClimbingStairsExamples(t *testing.T) {
	if got := minCostClimbingStairs([]int{10, 15, 20}); got != 15 {
		t.Fatalf("minCostClimbingStairs() = %d, want 15", got)
	}
	cost := []int{1, 100, 1, 1, 1, 100, 1, 1, 100, 1}
	if got := minCostClimbingStairs(cost); got != 6 {
		t.Fatalf("minCostClimbingStairs() = %d, want 6", got)
	}
}

package leetcode

import "testing"

func TestMinCostToSupplyWaterExamples(t *testing.T) {
	if got := minCostToSupplyWater(3, []int{1, 2, 2}, [][]int{{1, 2, 1}, {2, 3, 1}}); got != 3 {
		t.Fatalf("minCostToSupplyWater() = %d, want 3", got)
	}
	if got := minCostToSupplyWater(2, []int{1, 1}, [][]int{{1, 2, 1}, {1, 2, 2}}); got != 2 {
		t.Fatalf("minCostToSupplyWater() = %d, want 2", got)
	}
}

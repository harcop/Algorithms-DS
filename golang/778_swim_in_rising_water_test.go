package leetcode

import "testing"

func TestSwimInWaterExamples(t *testing.T) {
	if got := swimInWater([][]int{{0, 2}, {1, 3}}); got != 3 {
		t.Fatalf("swimInWater() = %d, want 3", got)
	}
	grid := [][]int{
		{0, 1, 2, 3, 4},
		{24, 23, 22, 21, 5},
		{12, 13, 14, 15, 16},
		{11, 17, 18, 19, 20},
		{10, 9, 8, 7, 6},
	}
	if got := swimInWater(grid); got != 16 {
		t.Fatalf("swimInWater() = %d, want 16", got)
	}
}

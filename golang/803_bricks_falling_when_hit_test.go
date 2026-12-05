package leetcode

import "testing"

func TestHitBricksExamples(t *testing.T) {
	grid := [][]int{{1, 0, 0, 0}, {1, 1, 1, 0}}
	got := hitBricks(grid, [][]int{{1, 0}})
	if !sameInts(got, []int{2}) {
		t.Fatalf("hitBricks() = %v, want [2]", got)
	}
	grid = [][]int{{1, 0, 0, 0}, {1, 1, 0, 0}}
	got = hitBricks(grid, [][]int{{1, 1}, {1, 0}})
	if !sameInts(got, []int{0, 0}) {
		t.Fatalf("hitBricks() = %v, want [0 0]", got)
	}
}

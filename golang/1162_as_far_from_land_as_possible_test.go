package leetcode

import "testing"

func TestMaxDistanceFromLandExamples(t *testing.T) {
	if got := maxDistanceFromLand([][]int{{1, 0, 1}, {0, 0, 0}, {1, 0, 1}}); got != 2 {
		t.Fatalf("maxDistanceFromLand() = %d, want 2", got)
	}
	if got := maxDistanceFromLand([][]int{{1, 0, 0}, {0, 0, 0}, {0, 0, 0}}); got != 4 {
		t.Fatalf("maxDistanceFromLand() = %d, want 4", got)
	}
	if got := maxDistanceFromLand([][]int{{0, 0}, {0, 0}}); got != -1 {
		t.Fatalf("maxDistanceFromLand() = %d, want -1", got)
	}
}

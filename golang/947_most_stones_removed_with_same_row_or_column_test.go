package leetcode

import "testing"

func TestRemoveStonesExamples(t *testing.T) {
	stones := [][]int{{0, 0}, {0, 1}, {1, 0}, {1, 2}, {2, 1}, {2, 2}}
	if got := removeStones(stones); got != 5 {
		t.Fatalf("removeStones() = %d, want 5", got)
	}
	stones = [][]int{{0, 0}, {0, 2}, {1, 1}, {2, 0}, {2, 2}}
	if got := removeStones(stones); got != 3 {
		t.Fatalf("removeStones() = %d, want 3", got)
	}
	if got := removeStones([][]int{{0, 0}}); got != 0 {
		t.Fatalf("removeStones() = %d, want 0", got)
	}
}

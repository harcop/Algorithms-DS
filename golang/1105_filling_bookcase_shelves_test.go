package leetcode

import "testing"

func TestMinHeightShelvesExamples(t *testing.T) {
	if got := minHeightShelves([][]int{{1, 1}, {2, 3}, {2, 3}, {1, 1}, {1, 1}, {1, 1}, {1, 2}}, 4); got != 6 {
		t.Fatalf("minHeightShelves() = %d, want 6", got)
	}
	if got := minHeightShelves([][]int{{1, 3}, {2, 4}, {3, 2}}, 6); got != 4 {
		t.Fatalf("minHeightShelves() = %d, want 4", got)
	}
}

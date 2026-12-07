package leetcode

import "testing"

func TestLargestIslandExamples(t *testing.T) {
	if got := largestIsland([][]int{{1, 0}, {0, 1}}); got != 3 {
		t.Fatalf("largestIsland() = %d, want 3", got)
	}
	if got := largestIsland([][]int{{1, 1}, {1, 0}}); got != 4 {
		t.Fatalf("largestIsland() = %d, want 4", got)
	}
	if got := largestIsland([][]int{{1, 1}, {1, 1}}); got != 4 {
		t.Fatalf("largestIsland() = %d, want 4", got)
	}
}

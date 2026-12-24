package leetcode

import "testing"

func TestMaximumMinimumPathExamples(t *testing.T) {
	if got := maximumMinimumPath([][]int{{5, 4, 5}, {1, 2, 6}, {7, 4, 6}}); got != 4 {
		t.Fatalf("maximumMinimumPath() = %d, want 4", got)
	}
	if got := maximumMinimumPath([][]int{{2, 2, 1, 2, 2, 2}, {1, 2, 2, 2, 1, 2}}); got != 2 {
		t.Fatalf("maximumMinimumPath() = %d, want 2", got)
	}
	if got := maximumMinimumPath([][]int{{3, 4, 6, 3, 4}, {0, 2, 1, 1, 7}, {8, 8, 3, 2, 7}, {3, 2, 4, 9, 8}, {4, 1, 2, 0, 0}, {4, 6, 5, 4, 3}}); got != 3 {
		t.Fatalf("maximumMinimumPath() = %d, want 3", got)
	}
}

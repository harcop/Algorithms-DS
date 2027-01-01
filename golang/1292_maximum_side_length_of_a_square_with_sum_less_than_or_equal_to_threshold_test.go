package leetcode

import "testing"

func TestMaxSideLengthExamples(t *testing.T) {
	mat := [][]int{{1, 1, 3, 2, 4, 3, 2}, {1, 1, 3, 2, 4, 3, 2}, {1, 1, 3, 2, 4, 3, 2}}
	if got := maxSideLength(mat, 4); got != 2 {
		t.Fatalf("maxSideLength() = %d, want 2", got)
	}
	mat = [][]int{{2, 2, 2, 2, 2}, {2, 2, 2, 2, 2}, {2, 2, 2, 2, 2}, {2, 2, 2, 2, 2}, {2, 2, 2, 2, 2}}
	if got := maxSideLength(mat, 1); got != 0 {
		t.Fatalf("maxSideLength() = %d, want 0", got)
	}
}

package leetcode

import "testing"

func TestUniquePathsIIIExamples(t *testing.T) {
	if got := uniquePathsIII([][]int{{1, 0, 0, 0}, {0, 0, 0, 0}, {0, 0, 2, -1}}); got != 2 {
		t.Fatalf("uniquePathsIII() = %d, want 2", got)
	}
	if got := uniquePathsIII([][]int{{1, 0, 0, 0}, {0, 0, 0, 0}, {0, 0, 0, 2}}); got != 4 {
		t.Fatalf("uniquePathsIII() = %d, want 4", got)
	}
	if got := uniquePathsIII([][]int{{0, 1}, {2, 0}}); got != 0 {
		t.Fatalf("uniquePathsIII() = %d, want 0", got)
	}
}

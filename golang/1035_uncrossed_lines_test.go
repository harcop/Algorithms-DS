package leetcode

import "testing"

func TestMaxUncrossedLinesExamples(t *testing.T) {
	if got := maxUncrossedLines([]int{1, 4, 2}, []int{1, 2, 4}); got != 2 {
		t.Fatalf("maxUncrossedLines() = %d, want 2", got)
	}
	if got := maxUncrossedLines([]int{2, 5, 1, 2, 5}, []int{10, 5, 2, 1, 5, 2}); got != 3 {
		t.Fatalf("maxUncrossedLines() = %d, want 3", got)
	}
	if got := maxUncrossedLines([]int{1, 3, 7, 1, 7, 5}, []int{1, 9, 2, 5, 1}); got != 2 {
		t.Fatalf("maxUncrossedLines() = %d, want 2", got)
	}
}

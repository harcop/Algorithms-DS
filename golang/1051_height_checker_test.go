package leetcode

import "testing"

func TestHeightCheckerExamples(t *testing.T) {
	if got := heightChecker([]int{1, 1, 4, 2, 1, 3}); got != 3 {
		t.Fatalf("heightChecker() = %d, want 3", got)
	}
	if got := heightChecker([]int{5, 1, 2, 3, 4}); got != 5 {
		t.Fatalf("heightChecker() = %d, want 5", got)
	}
	if got := heightChecker([]int{1, 2, 3, 4, 5}); got != 0 {
		t.Fatalf("heightChecker() = %d, want 0", got)
	}
}

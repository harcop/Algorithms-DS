package leetcode

import "testing"

func TestMinFallingPathSumIIExamples(t *testing.T) {
	if got := minFallingPathSumII([][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}); got != 13 {
		t.Fatalf("minFallingPathSumII() = %d, want 13", got)
	}
	if got := minFallingPathSumII([][]int{{7}}); got != 7 {
		t.Fatalf("minFallingPathSumII() = %d, want 7", got)
	}
}

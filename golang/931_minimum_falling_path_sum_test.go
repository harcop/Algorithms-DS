package leetcode

import "testing"

func TestMinFallingPathSumExamples(t *testing.T) {
	if got := minFallingPathSum([][]int{{2, 1, 3}, {6, 5, 4}, {7, 8, 9}}); got != 13 {
		t.Fatalf("minFallingPathSum() = %d, want 13", got)
	}
	if got := minFallingPathSum([][]int{{-19, 57}, {-40, -5}}); got != -59 {
		t.Fatalf("minFallingPathSum() = %d, want -59", got)
	}
}

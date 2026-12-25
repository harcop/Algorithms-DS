package leetcode

import "testing"

func TestMaxAbsValExprExamples(t *testing.T) {
	if got := maxAbsValExpr([]int{1, 2, 3, 4}, []int{-1, 4, 5, 6}); got != 13 {
		t.Fatalf("maxAbsValExpr() = %d, want 13", got)
	}
	if got := maxAbsValExpr([]int{1, -2, -5, 0, 10}, []int{0, -2, -1, -7, -4}); got != 20 {
		t.Fatalf("maxAbsValExpr() = %d, want 20", got)
	}
}

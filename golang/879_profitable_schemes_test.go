package leetcode

import "testing"

func TestProfitableSchemesExamples(t *testing.T) {
	if got := profitableSchemes(5, 3, []int{2, 2}, []int{2, 3}); got != 2 {
		t.Fatalf("profitableSchemes() = %d, want 2", got)
	}
	if got := profitableSchemes(10, 5, []int{2, 3, 5}, []int{6, 7, 8}); got != 7 {
		t.Fatalf("profitableSchemes() = %d, want 7", got)
	}
}

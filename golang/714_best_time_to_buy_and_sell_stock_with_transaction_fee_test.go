package leetcode

import "testing"

func TestMaxProfitWithFeeExamples(t *testing.T) {
	if got := maxProfitWithFee([]int{1, 3, 2, 8, 4, 9}, 2); got != 8 {
		t.Fatalf("maxProfitWithFee() = %d, want 8", got)
	}
	if got := maxProfitWithFee([]int{1, 3, 7, 5, 10, 3}, 3); got != 6 {
		t.Fatalf("maxProfitWithFee() = %d, want 6", got)
	}
}

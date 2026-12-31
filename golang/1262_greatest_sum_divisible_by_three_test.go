package leetcode

import "testing"

func TestMaxSumDivThreeExamples(t *testing.T) {
	if got := maxSumDivThree([]int{3, 6, 5, 1, 8}); got != 18 {
		t.Fatalf("maxSumDivThree() = %d, want 18", got)
	}
	if got := maxSumDivThree([]int{4}); got != 0 {
		t.Fatalf("maxSumDivThree() = %d, want 0", got)
	}
	if got := maxSumDivThree([]int{1, 2, 3, 4, 4}); got != 12 {
		t.Fatalf("maxSumDivThree() = %d, want 12", got)
	}
}

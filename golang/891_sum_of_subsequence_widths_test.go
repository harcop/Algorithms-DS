package leetcode

import "testing"

func TestSumSubseqWidthsExamples(t *testing.T) {
	if got := sumSubseqWidths([]int{2, 1, 3}); got != 6 {
		t.Fatalf("sumSubseqWidths() = %d, want 6", got)
	}
	if got := sumSubseqWidths([]int{2}); got != 0 {
		t.Fatalf("sumSubseqWidths() = %d, want 0", got)
	}
}

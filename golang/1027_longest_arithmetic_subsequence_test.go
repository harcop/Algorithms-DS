package leetcode

import "testing"

func TestLongestArithSeqLengthExamples(t *testing.T) {
	if got := longestArithSeqLength([]int{3, 6, 9, 12}); got != 4 {
		t.Fatalf("longestArithSeqLength() = %d, want 4", got)
	}
	if got := longestArithSeqLength([]int{9, 4, 7, 2, 10}); got != 3 {
		t.Fatalf("longestArithSeqLength() = %d, want 3", got)
	}
	if got := longestArithSeqLength([]int{20, 1, 15, 3, 10, 5, 8}); got != 4 {
		t.Fatalf("longestArithSeqLength() = %d, want 4", got)
	}
}

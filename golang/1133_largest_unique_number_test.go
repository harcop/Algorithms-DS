package leetcode

import "testing"

func TestLargestUniqueNumberExamples(t *testing.T) {
	if got := largestUniqueNumber([]int{5, 7, 3, 9, 4, 9, 8, 3, 1}); got != 8 {
		t.Fatalf("largestUniqueNumber() = %d, want 8", got)
	}
	if got := largestUniqueNumber([]int{9, 9, 8, 8}); got != -1 {
		t.Fatalf("largestUniqueNumber() = %d, want -1", got)
	}
}

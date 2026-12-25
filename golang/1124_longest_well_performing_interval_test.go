package leetcode

import "testing"

func TestLongestWPIExamples(t *testing.T) {
	if got := longestWPI([]int{9, 9, 6, 0, 6, 6, 9}); got != 3 {
		t.Fatalf("longestWPI() = %d, want 3", got)
	}
	if got := longestWPI([]int{6, 6, 6}); got != 0 {
		t.Fatalf("longestWPI() = %d, want 0", got)
	}
}

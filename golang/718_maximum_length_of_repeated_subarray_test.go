package leetcode

import "testing"

func TestFindLengthExamples(t *testing.T) {
	if got := findLength([]int{1, 2, 3, 2, 1}, []int{3, 2, 1, 4, 7}); got != 3 {
		t.Fatalf("findLength() = %d, want 3", got)
	}
	if got := findLength([]int{0, 0, 0, 0, 0}, []int{0, 0, 0, 0, 0}); got != 5 {
		t.Fatalf("findLength() = %d, want 5", got)
	}
}

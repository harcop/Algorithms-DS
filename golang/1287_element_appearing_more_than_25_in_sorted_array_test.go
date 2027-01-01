package leetcode

import "testing"

func TestFindSpecialIntegerExamples(t *testing.T) {
	if got := findSpecialInteger([]int{1, 2, 2, 6, 6, 6, 6, 7, 10}); got != 6 {
		t.Fatalf("findSpecialInteger() = %d, want 6", got)
	}
	if got := findSpecialInteger([]int{1, 1}); got != 1 {
		t.Fatalf("findSpecialInteger() = %d, want 1", got)
	}
}

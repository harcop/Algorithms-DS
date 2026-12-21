package leetcode

import "testing"

func TestMaxSatisfiedExamples(t *testing.T) {
	if got := maxSatisfied([]int{1, 0, 1, 2, 1, 1, 7, 5}, []int{0, 1, 0, 1, 0, 1, 0, 1}, 3); got != 16 {
		t.Fatalf("maxSatisfied() = %d, want 16", got)
	}
	if got := maxSatisfied([]int{1}, []int{0}, 1); got != 1 {
		t.Fatalf("maxSatisfied() = %d, want 1", got)
	}
}

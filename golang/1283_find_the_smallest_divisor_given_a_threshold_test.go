package leetcode

import "testing"

func TestSmallestDivisorExamples(t *testing.T) {
	if got := smallestDivisor([]int{1, 2, 5, 9}, 6); got != 5 {
		t.Fatalf("smallestDivisor() = %d, want 5", got)
	}
	if got := smallestDivisor([]int{44, 22, 33, 11, 1}, 5); got != 44 {
		t.Fatalf("smallestDivisor() = %d, want 44", got)
	}
}

package leetcode

import "testing"

func TestSmallestDistancePairExamples(t *testing.T) {
	if got := smallestDistancePair([]int{1, 3, 1}, 1); got != 0 {
		t.Fatalf("smallestDistancePair() = %d, want 0", got)
	}
	if got := smallestDistancePair([]int{1, 1, 1}, 2); got != 0 {
		t.Fatalf("smallestDistancePair() = %d, want 0", got)
	}
	if got := smallestDistancePair([]int{1, 6, 1}, 3); got != 5 {
		t.Fatalf("smallestDistancePair() = %d, want 5", got)
	}
}

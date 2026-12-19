package leetcode

import "testing"

func TestMaxScoreSightseeingPairExamples(t *testing.T) {
	if got := maxScoreSightseeingPair([]int{8, 1, 5, 2, 6}); got != 11 {
		t.Fatalf("maxScoreSightseeingPair() = %d, want 11", got)
	}
	if got := maxScoreSightseeingPair([]int{1, 2}); got != 2 {
		t.Fatalf("maxScoreSightseeingPair() = %d, want 2", got)
	}
}

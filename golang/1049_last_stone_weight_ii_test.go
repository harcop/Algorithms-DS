package leetcode

import "testing"

func TestLastStoneWeightIIExamples(t *testing.T) {
	if got := lastStoneWeightII([]int{2, 7, 4, 1, 8, 1}); got != 1 {
		t.Fatalf("lastStoneWeightII() = %d, want 1", got)
	}
	if got := lastStoneWeightII([]int{31, 26, 33, 21, 40}); got != 5 {
		t.Fatalf("lastStoneWeightII() = %d, want 5", got)
	}
}

package leetcode

import "testing"

func TestLastStoneWeightExamples(t *testing.T) {
	if got := lastStoneWeight([]int{2, 7, 4, 1, 8, 1}); got != 1 {
		t.Fatalf("lastStoneWeight() = %d, want 1", got)
	}
	if got := lastStoneWeight([]int{1}); got != 1 {
		t.Fatalf("lastStoneWeight() = %d, want 1", got)
	}
}

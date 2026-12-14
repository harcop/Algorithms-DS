package leetcode

import "testing"

func TestNumSubarraysWithSumExamples(t *testing.T) {
	if got := numSubarraysWithSum([]int{1, 0, 1, 0, 1}, 2); got != 4 {
		t.Fatalf("numSubarraysWithSum() = %d, want 4", got)
	}
	if got := numSubarraysWithSum([]int{0, 0, 0, 0, 0}, 0); got != 15 {
		t.Fatalf("numSubarraysWithSum() = %d, want 15", got)
	}
}

package leetcode

import "testing"

func TestSubarraysWithKDistinctExamples(t *testing.T) {
	if got := subarraysWithKDistinct([]int{1, 2, 1, 2, 3}, 2); got != 7 {
		t.Fatalf("subarraysWithKDistinct() = %d, want 7", got)
	}
	if got := subarraysWithKDistinct([]int{1, 2, 1, 3, 4}, 3); got != 3 {
		t.Fatalf("subarraysWithKDistinct() = %d, want 3", got)
	}
}

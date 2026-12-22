package leetcode

import "testing"

func TestValidSubarraysExamples(t *testing.T) {
	if got := validSubarrays([]int{1, 4, 2, 5, 3}); got != 11 {
		t.Fatalf("validSubarrays() = %d, want 11", got)
	}
	if got := validSubarrays([]int{3, 2, 1}); got != 3 {
		t.Fatalf("validSubarrays() = %d, want 3", got)
	}
	if got := validSubarrays([]int{2, 2, 2}); got != 6 {
		t.Fatalf("validSubarrays() = %d, want 6", got)
	}
}

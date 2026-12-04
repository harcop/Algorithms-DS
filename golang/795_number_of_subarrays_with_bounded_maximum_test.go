package leetcode

import "testing"

func TestNumSubarrayBoundedMaxExample(t *testing.T) {
	got := numSubarrayBoundedMax([]int{2, 1, 4, 3}, 2, 3)
	if got != 3 {
		t.Fatalf("numSubarrayBoundedMax() = %d, want 3", got)
	}
}

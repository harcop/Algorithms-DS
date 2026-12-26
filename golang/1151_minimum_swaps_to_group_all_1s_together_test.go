package leetcode

import "testing"

func TestMinSwapsExamples(t *testing.T) {
	if got := minSwaps([]int{1, 0, 1, 0, 1}); got != 1 {
		t.Fatalf("minSwaps() = %d, want 1", got)
	}
	if got := minSwaps([]int{0, 0, 0, 1, 0}); got != 0 {
		t.Fatalf("minSwaps() = %d, want 0", got)
	}
	if got := minSwaps([]int{1, 0, 1, 0, 1, 0, 0, 1, 1, 0, 1}); got != 3 {
		t.Fatalf("minSwaps() = %d, want 3", got)
	}
}

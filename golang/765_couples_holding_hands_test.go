package leetcode

import "testing"

func TestMinSwapsCouplesExamples(t *testing.T) {
	if got := minSwapsCouples([]int{0, 2, 1, 3}); got != 1 {
		t.Fatalf("minSwapsCouples() = %d, want 1", got)
	}
	if got := minSwapsCouples([]int{3, 2, 0, 1}); got != 0 {
		t.Fatalf("minSwapsCouples() = %d, want 0", got)
	}
}

package leetcode

import "testing"

func TestMinSwapExample(t *testing.T) {
	if got := minSwap([]int{1, 3, 5, 4}, []int{1, 2, 3, 7}); got != 1 {
		t.Fatalf("minSwap() = %d, want 1", got)
	}
}

package leetcode

import "testing"

func TestTwoSumLessThanKExamples(t *testing.T) {
	if got := twoSumLessThanK([]int{34, 23, 1, 24, 75, 33, 54, 8}, 60); got != 58 {
		t.Fatalf("twoSumLessThanK() = %d, want 58", got)
	}
	if got := twoSumLessThanK([]int{10, 20, 30}, 15); got != -1 {
		t.Fatalf("twoSumLessThanK() = %d, want -1", got)
	}
}

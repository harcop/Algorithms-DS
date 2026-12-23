package leetcode

import "testing"

func TestSumOfDigitsExamples(t *testing.T) {
	if got := sumOfDigits([]int{34, 23, 1, 24, 75, 33, 54, 8}); got != 0 {
		t.Fatalf("sumOfDigits() = %d, want 0", got)
	}
	if got := sumOfDigits([]int{99, 77, 33, 66, 55}); got != 1 {
		t.Fatalf("sumOfDigits() = %d, want 1", got)
	}
}

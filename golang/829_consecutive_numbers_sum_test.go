package leetcode

import "testing"

func TestConsecutiveNumbersSumExamples(t *testing.T) {
	if got := consecutiveNumbersSum(5); got != 2 {
		t.Fatalf("consecutiveNumbersSum(5) = %d, want 2", got)
	}
	if got := consecutiveNumbersSum(9); got != 3 {
		t.Fatalf("consecutiveNumbersSum(9) = %d, want 3", got)
	}
	if got := consecutiveNumbersSum(15); got != 4 {
		t.Fatalf("consecutiveNumbersSum(15) = %d, want 4", got)
	}
}

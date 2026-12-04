package leetcode

import "testing"

func TestRotatedDigitsExamples(t *testing.T) {
	if got := rotatedDigits(10); got != 4 {
		t.Fatalf("rotatedDigits(10) = %d, want 4", got)
	}
	if got := rotatedDigits(1); got != 0 {
		t.Fatalf("rotatedDigits(1) = %d, want 0", got)
	}
}

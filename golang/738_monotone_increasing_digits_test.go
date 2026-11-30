package leetcode

import "testing"

func TestMonotoneIncreasingDigitsExamples(t *testing.T) {
	if got := monotoneIncreasingDigits(10); got != 9 {
		t.Fatalf("monotoneIncreasingDigits(10) = %d, want 9", got)
	}
	if got := monotoneIncreasingDigits(1234); got != 1234 {
		t.Fatalf("monotoneIncreasingDigits(1234) = %d, want 1234", got)
	}
	if got := monotoneIncreasingDigits(332); got != 299 {
		t.Fatalf("monotoneIncreasingDigits(332) = %d, want 299", got)
	}
}

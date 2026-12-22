package leetcode

import "testing"

func TestDigitsCountExamples(t *testing.T) {
	if got := digitsCount(1, 1, 13); got != 6 {
		t.Fatalf("digitsCount() = %d, want 6", got)
	}
	if got := digitsCount(3, 100, 250); got != 35 {
		t.Fatalf("digitsCount() = %d, want 35", got)
	}
}

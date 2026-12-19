package leetcode

import "testing"

func TestNumDupDigitsAtMostNExamples(t *testing.T) {
	if got := numDupDigitsAtMostN(20); got != 1 {
		t.Fatalf("numDupDigitsAtMostN() = %d, want 1", got)
	}
	if got := numDupDigitsAtMostN(100); got != 10 {
		t.Fatalf("numDupDigitsAtMostN() = %d, want 10", got)
	}
	if got := numDupDigitsAtMostN(1000); got != 262 {
		t.Fatalf("numDupDigitsAtMostN() = %d, want 262", got)
	}
}

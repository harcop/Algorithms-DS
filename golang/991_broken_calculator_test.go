package leetcode

import "testing"

func TestBrokenCalcExamples(t *testing.T) {
	if got := brokenCalc(2, 3); got != 2 {
		t.Fatalf("brokenCalc() = %d, want 2", got)
	}
	if got := brokenCalc(5, 8); got != 2 {
		t.Fatalf("brokenCalc() = %d, want 2", got)
	}
	if got := brokenCalc(3, 10); got != 3 {
		t.Fatalf("brokenCalc() = %d, want 3", got)
	}
}

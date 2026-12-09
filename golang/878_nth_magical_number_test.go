package leetcode

import "testing"

func TestNthMagicalNumberExamples(t *testing.T) {
	if got := nthMagicalNumber(1, 2, 3); got != 2 {
		t.Fatalf("nthMagicalNumber() = %d, want 2", got)
	}
	if got := nthMagicalNumber(4, 2, 3); got != 6 {
		t.Fatalf("nthMagicalNumber() = %d, want 6", got)
	}
	if got := nthMagicalNumber(5, 2, 4); got != 10 {
		t.Fatalf("nthMagicalNumber() = %d, want 10", got)
	}
}

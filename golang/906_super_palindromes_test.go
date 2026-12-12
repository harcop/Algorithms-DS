package leetcode

import "testing"

func TestSuperpalindromesInRangeExamples(t *testing.T) {
	if got := superpalindromesInRange("4", "1000"); got != 4 {
		t.Fatalf("superpalindromesInRange() = %d, want 4", got)
	}
	if got := superpalindromesInRange("1", "2"); got != 1 {
		t.Fatalf("superpalindromesInRange() = %d, want 1", got)
	}
}

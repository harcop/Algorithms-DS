package leetcode

import "testing"

func TestReachNumberExamples(t *testing.T) {
	if got := reachNumber(2); got != 3 {
		t.Fatalf("reachNumber(2) = %d, want 3", got)
	}
	if got := reachNumber(3); got != 2 {
		t.Fatalf("reachNumber(3) = %d, want 2", got)
	}
}

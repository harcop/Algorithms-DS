package leetcode

import "testing"

func TestPreimageSizeFZFExamples(t *testing.T) {
	if got := preimageSizeFZF(0); got != 5 {
		t.Fatalf("preimageSizeFZF(0) = %d, want 5", got)
	}
	if got := preimageSizeFZF(5); got != 0 {
		t.Fatalf("preimageSizeFZF(5) = %d, want 0", got)
	}
	if got := preimageSizeFZF(3); got != 5 {
		t.Fatalf("preimageSizeFZF(3) = %d, want 5", got)
	}
}

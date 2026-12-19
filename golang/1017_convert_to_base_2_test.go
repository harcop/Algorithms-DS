package leetcode

import "testing"

func TestBaseNeg2Examples(t *testing.T) {
	if got := baseNeg2(2); got != "110" {
		t.Fatalf("baseNeg2() = %q, want 110", got)
	}
	if got := baseNeg2(3); got != "111" {
		t.Fatalf("baseNeg2() = %q, want 111", got)
	}
	if got := baseNeg2(4); got != "100" {
		t.Fatalf("baseNeg2() = %q, want 100", got)
	}
}

package leetcode

import "testing"

func TestKnightDialerExamples(t *testing.T) {
	if got := knightDialer(1); got != 10 {
		t.Fatalf("knightDialer(1) = %d, want 10", got)
	}
	if got := knightDialer(2); got != 20 {
		t.Fatalf("knightDialer(2) = %d, want 20", got)
	}
	if got := knightDialer(3131); got != 136006598 {
		t.Fatalf("knightDialer(3131) = %d, want 136006598", got)
	}
}

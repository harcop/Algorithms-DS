package leetcode

import "testing"

func TestNumberOfWaysExamples(t *testing.T) {
	if got := numberOfWays(2); got != 1 {
		t.Fatalf("numberOfWays(2) = %d, want 1", got)
	}
	if got := numberOfWays(4); got != 2 {
		t.Fatalf("numberOfWays(4) = %d, want 2", got)
	}
	if got := numberOfWays(6); got != 5 {
		t.Fatalf("numberOfWays(6) = %d, want 5", got)
	}
}

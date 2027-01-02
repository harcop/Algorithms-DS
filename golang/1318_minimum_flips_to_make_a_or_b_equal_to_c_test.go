package leetcode

import "testing"

func TestMinFlipsOrEqualExamples(t *testing.T) {
	if got := minFlipsOrEqual(2, 6, 5); got != 3 {
		t.Fatalf("minFlipsOrEqual() = %d, want 3", got)
	}
	if got := minFlipsOrEqual(4, 2, 7); got != 1 {
		t.Fatalf("minFlipsOrEqual() = %d, want 1", got)
	}
	if got := minFlipsOrEqual(1, 2, 3); got != 0 {
		t.Fatalf("minFlipsOrEqual() = %d, want 0", got)
	}
}

package leetcode

import "testing"

func TestBinaryGapExamples(t *testing.T) {
	if got := binaryGap(22); got != 2 {
		t.Fatalf("binaryGap() = %d, want 2", got)
	}
	if got := binaryGap(8); got != 0 {
		t.Fatalf("binaryGap() = %d, want 0", got)
	}
	if got := binaryGap(5); got != 2 {
		t.Fatalf("binaryGap() = %d, want 2", got)
	}
}

package leetcode

import "testing"

func TestMinKBitFlipsExamples(t *testing.T) {
	if got := minKBitFlips([]int{0, 1, 0}, 1); got != 2 {
		t.Fatalf("minKBitFlips() = %d, want 2", got)
	}
	if got := minKBitFlips([]int{1, 1, 0}, 2); got != -1 {
		t.Fatalf("minKBitFlips() = %d, want -1", got)
	}
	if got := minKBitFlips([]int{0, 0, 0, 1, 0, 1, 1, 0}, 3); got != 3 {
		t.Fatalf("minKBitFlips() = %d, want 3", got)
	}
}

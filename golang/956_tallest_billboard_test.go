package leetcode

import "testing"

func TestTallestBillboardExamples(t *testing.T) {
	if got := tallestBillboard([]int{1, 2, 3, 6}); got != 6 {
		t.Fatalf("tallestBillboard() = %d, want 6", got)
	}
	if got := tallestBillboard([]int{1, 2, 3, 4, 5, 6}); got != 10 {
		t.Fatalf("tallestBillboard() = %d, want 10", got)
	}
	if got := tallestBillboard([]int{1, 2}); got != 0 {
		t.Fatalf("tallestBillboard() = %d, want 0", got)
	}
}

package leetcode

import "testing"

func TestStoneGameIIExamples(t *testing.T) {
	if got := stoneGameII([]int{2, 7, 9, 4, 4}); got != 10 {
		t.Fatalf("stoneGameII() = %d, want 10", got)
	}
	if got := stoneGameII([]int{1, 2, 3, 4, 5, 100}); got != 104 {
		t.Fatalf("stoneGameII() = %d, want 104", got)
	}
}

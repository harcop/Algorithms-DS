package leetcode

import "testing"

func TestNumPairsDivisibleBy60Examples(t *testing.T) {
	if got := numPairsDivisibleBy60([]int{30, 20, 150, 100, 40}); got != 3 {
		t.Fatalf("numPairsDivisibleBy60() = %d, want 3", got)
	}
	if got := numPairsDivisibleBy60([]int{60, 60, 60}); got != 3 {
		t.Fatalf("numPairsDivisibleBy60() = %d, want 3", got)
	}
}

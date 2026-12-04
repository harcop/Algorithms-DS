package leetcode

import "testing"

func TestNumRabbitsExamples(t *testing.T) {
	if got := numRabbits([]int{1, 1, 2}); got != 5 {
		t.Fatalf("numRabbits() = %d, want 5", got)
	}
	if got := numRabbits([]int{10, 10, 10}); got != 11 {
		t.Fatalf("numRabbits() = %d, want 11", got)
	}
}

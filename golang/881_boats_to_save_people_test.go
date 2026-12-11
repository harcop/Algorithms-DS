package leetcode

import "testing"

func TestNumRescueBoatsExamples(t *testing.T) {
	if got := numRescueBoats([]int{1, 2}, 3); got != 1 {
		t.Fatalf("numRescueBoats() = %d, want 1", got)
	}
	if got := numRescueBoats([]int{3, 2, 2, 1}, 3); got != 3 {
		t.Fatalf("numRescueBoats() = %d, want 3", got)
	}
	if got := numRescueBoats([]int{3, 5, 3, 4}, 5); got != 4 {
		t.Fatalf("numRescueBoats() = %d, want 4", got)
	}
}

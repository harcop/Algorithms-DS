package leetcode

import "testing"

func TestSuperEggDropExamples(t *testing.T) {
	if got := superEggDrop(1, 2); got != 2 {
		t.Fatalf("superEggDrop() = %d, want 2", got)
	}
	if got := superEggDrop(2, 6); got != 3 {
		t.Fatalf("superEggDrop() = %d, want 3", got)
	}
	if got := superEggDrop(3, 14); got != 4 {
		t.Fatalf("superEggDrop() = %d, want 4", got)
	}
}

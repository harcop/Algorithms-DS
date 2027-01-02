package leetcode

import "testing"

func TestMaxJumpsExamples(t *testing.T) {
	if got := maxJumps([]int{6, 4, 14, 6, 8, 13, 9, 7, 10, 6, 12}, 2); got != 4 {
		t.Fatalf("maxJumps() = %d, want 4", got)
	}
	if got := maxJumps([]int{3, 3, 3, 3, 3}, 3); got != 1 {
		t.Fatalf("maxJumps() = %d, want 1", got)
	}
	if got := maxJumps([]int{7, 6, 5, 4, 3, 2, 1}, 1); got != 7 {
		t.Fatalf("maxJumps() = %d, want 7", got)
	}
}

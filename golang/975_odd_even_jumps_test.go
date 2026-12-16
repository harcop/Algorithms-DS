package leetcode

import "testing"

func TestOddEvenJumpsExamples(t *testing.T) {
	if got := oddEvenJumps([]int{10, 13, 12, 14, 15}); got != 2 {
		t.Fatalf("oddEvenJumps() = %d, want 2", got)
	}
	if got := oddEvenJumps([]int{2, 3, 1, 1, 4}); got != 3 {
		t.Fatalf("oddEvenJumps() = %d, want 3", got)
	}
	if got := oddEvenJumps([]int{5, 1, 3, 4, 2}); got != 3 {
		t.Fatalf("oddEvenJumps() = %d, want 3", got)
	}
}

package leetcode

import "testing"

func TestMaxDistToClosestExamples(t *testing.T) {
	if got := maxDistToClosest([]int{1, 0, 0, 0, 1, 0, 1}); got != 2 {
		t.Fatalf("maxDistToClosest() = %d, want 2", got)
	}
	if got := maxDistToClosest([]int{1, 0, 0, 0}); got != 3 {
		t.Fatalf("maxDistToClosest() = %d, want 3", got)
	}
	if got := maxDistToClosest([]int{0, 1}); got != 1 {
		t.Fatalf("maxDistToClosest() = %d, want 1", got)
	}
}

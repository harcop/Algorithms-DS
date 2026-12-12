package leetcode

import "testing"

func TestPartitionDisjointExamples(t *testing.T) {
	if got := partitionDisjoint([]int{5, 0, 3, 8, 6}); got != 3 {
		t.Fatalf("partitionDisjoint() = %d, want 3", got)
	}
	if got := partitionDisjoint([]int{1, 1, 1, 0, 6, 12}); got != 4 {
		t.Fatalf("partitionDisjoint() = %d, want 4", got)
	}
}

package leetcode

import "testing"

func TestMergeStonesExamples(t *testing.T) {
	if got := mergeStones([]int{3, 2, 4, 1}, 2); got != 20 {
		t.Fatalf("mergeStones() = %d, want 20", got)
	}
	if got := mergeStones([]int{3, 2, 4, 1}, 3); got != -1 {
		t.Fatalf("mergeStones() = %d, want -1", got)
	}
	if got := mergeStones([]int{3, 5, 1, 2, 6}, 3); got != 25 {
		t.Fatalf("mergeStones() = %d, want 25", got)
	}
}

package leetcode

import "testing"

func TestLongestMountainExamples(t *testing.T) {
	if got := longestMountain([]int{2, 1, 4, 7, 3, 2, 5}); got != 5 {
		t.Fatalf("longestMountain() = %d, want 5", got)
	}
	if got := longestMountain([]int{2, 2, 2}); got != 0 {
		t.Fatalf("longestMountain() = %d, want 0", got)
	}
}

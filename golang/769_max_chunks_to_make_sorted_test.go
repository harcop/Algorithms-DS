package leetcode

import "testing"

func TestMaxChunksToSortedExamples(t *testing.T) {
	if got := maxChunksToSorted([]int{4, 3, 2, 1, 0}); got != 1 {
		t.Fatalf("maxChunksToSorted() = %d, want 1", got)
	}
	if got := maxChunksToSorted([]int{1, 0, 2, 3, 4}); got != 4 {
		t.Fatalf("maxChunksToSorted() = %d, want 4", got)
	}
}

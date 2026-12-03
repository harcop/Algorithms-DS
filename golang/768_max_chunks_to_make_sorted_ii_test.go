package leetcode

import "testing"

func TestMaxChunksToSortedIIExamples(t *testing.T) {
	if got := maxChunksToSortedII([]int{5, 4, 3, 2, 1}); got != 1 {
		t.Fatalf("maxChunksToSortedII() = %d, want 1", got)
	}
	if got := maxChunksToSortedII([]int{2, 1, 3, 4, 4}); got != 4 {
		t.Fatalf("maxChunksToSortedII() = %d, want 4", got)
	}
}

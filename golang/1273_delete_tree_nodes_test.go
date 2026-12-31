package leetcode

import "testing"

func TestDeleteTreeNodesExamples(t *testing.T) {
	if got := deleteTreeNodes(7, []int{-1, 0, 0, 1, 2, 2, 2}, []int{1, -2, 4, 0, -2, -1, -1}); got != 2 {
		t.Fatalf("deleteTreeNodes() = %d, want 2", got)
	}
	if got := deleteTreeNodes(7, []int{-1, 0, 0, 1, 2, 2, 2}, []int{1, -2, 4, 0, -2, -1, -2}); got != 6 {
		t.Fatalf("deleteTreeNodes() = %d, want 6", got)
	}
}

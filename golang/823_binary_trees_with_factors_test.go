package leetcode

import "testing"

func TestNumFactoredBinaryTreesExamples(t *testing.T) {
	if got := numFactoredBinaryTrees([]int{2, 4}); got != 3 {
		t.Fatalf("numFactoredBinaryTrees() = %d, want 3", got)
	}
	if got := numFactoredBinaryTrees([]int{2, 4, 5, 10}); got != 7 {
		t.Fatalf("numFactoredBinaryTrees() = %d, want 7", got)
	}
}

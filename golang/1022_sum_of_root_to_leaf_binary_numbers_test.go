package leetcode

import "testing"

func TestSumRootToLeafExamples(t *testing.T) {
	root := makeTree(1,
		makeTree(0, makeTree(0, nil, nil), makeTree(1, nil, nil)),
		makeTree(1, makeTree(0, nil, nil), makeTree(1, nil, nil)))
	if got := sumRootToLeaf(root); got != 22 {
		t.Fatalf("sumRootToLeaf() = %d, want 22", got)
	}
	if got := sumRootToLeaf(makeTree(0, nil, nil)); got != 0 {
		t.Fatalf("sumRootToLeaf() = %d, want 0", got)
	}
}

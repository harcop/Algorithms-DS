package leetcode

import "testing"

func TestSmallestFromLeafExamples(t *testing.T) {
	root := makeTree(0,
		makeTree(1, makeTree(3, nil, nil), makeTree(4, nil, nil)),
		makeTree(2, makeTree(3, nil, nil), makeTree(4, nil, nil)))
	if got := smallestFromLeaf(root); got != "dba" {
		t.Fatalf("smallestFromLeaf() = %q, want dba", got)
	}
	root = makeTree(2,
		makeTree(2, nil, makeTree(1, makeTree(0, nil, nil), nil)),
		makeTree(1, makeTree(0, nil, nil), nil))
	if got := smallestFromLeaf(root); got != "abc" {
		t.Fatalf("smallestFromLeaf() = %q, want abc", got)
	}
}

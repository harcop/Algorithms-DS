package leetcode

import "testing"

func TestMaxAncestorDiffExamples(t *testing.T) {
	root := makeTree(8,
		makeTree(3, makeTree(1, nil, nil), makeTree(6, makeTree(4, nil, nil), makeTree(7, nil, nil))),
		makeTree(10, nil, makeTree(14, makeTree(13, nil, nil), nil)))
	if got := maxAncestorDiff(root); got != 7 {
		t.Fatalf("maxAncestorDiff() = %d, want 7", got)
	}
	root = makeTree(1, nil, makeTree(2, nil, makeTree(0, makeTree(3, nil, nil), nil)))
	if got := maxAncestorDiff(root); got != 3 {
		t.Fatalf("maxAncestorDiff() = %d, want 3", got)
	}
}

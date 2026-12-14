package leetcode

import "testing"

func TestRangeSumBSTExamples(t *testing.T) {
	root := makeTree(10,
		makeTree(5, makeTree(3, nil, nil), makeTree(7, nil, nil)),
		makeTree(15, nil, makeTree(18, nil, nil)))
	if got := rangeSumBST(root, 7, 15); got != 32 {
		t.Fatalf("rangeSumBST() = %d, want 32", got)
	}
	root = makeTree(10,
		makeTree(5, makeTree(3, makeTree(1, nil, nil), nil), makeTree(7, makeTree(6, nil, nil), nil)),
		makeTree(15, makeTree(13, nil, nil), makeTree(18, nil, nil)))
	if got := rangeSumBST(root, 6, 10); got != 23 {
		t.Fatalf("rangeSumBST() = %d, want 23", got)
	}
}

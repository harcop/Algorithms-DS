package leetcode

import "testing"

func TestSplitBSTExample(t *testing.T) {
	root := makeTree(4,
		makeTree(2, makeTree(1, nil, nil), makeTree(3, nil, nil)),
		makeTree(6, makeTree(5, nil, nil), makeTree(7, nil, nil)),
	)
	parts := splitBST(root, 2)
	small := makeTree(2, makeTree(1, nil, nil), nil)
	large := makeTree(4, makeTree(3, nil, nil), makeTree(6, makeTree(5, nil, nil), makeTree(7, nil, nil)))
	if !isSameTree(parts[0], small) || !isSameTree(parts[1], large) {
		t.Fatalf("splitBST() = (%s, %s), want (%s, %s)", tree2str(parts[0]), tree2str(parts[1]), tree2str(small), tree2str(large))
	}
}

package leetcode

import "testing"

func TestLcaDeepestLeavesExamples(t *testing.T) {
	root := makeTree(3, makeTree(5, makeTree(6, nil, nil), makeTree(2, makeTree(7, nil, nil), makeTree(4, nil, nil))), makeTree(1, makeTree(0, nil, nil), makeTree(8, nil, nil)))
	if got := lcaDeepestLeaves(root); !sameBinaryTree(got, makeTree(2, makeTree(7, nil, nil), makeTree(4, nil, nil))) {
		t.Fatal("lcaDeepestLeaves() did not return the subtree rooted at 2")
	}
	if got := lcaDeepestLeaves(makeTree(1, nil, nil)); !sameBinaryTree(got, makeTree(1, nil, nil)) {
		t.Fatal("lcaDeepestLeaves() did not return the single root")
	}
	root = makeTree(0, makeTree(1, nil, makeTree(2, nil, nil)), makeTree(3, nil, nil))
	if got := lcaDeepestLeaves(root); !sameBinaryTree(got, makeTree(2, nil, nil)) {
		t.Fatal("lcaDeepestLeaves() did not return the deepest leaf")
	}
}

package leetcode

import "testing"

func TestBstToGstExamples(t *testing.T) {
	root := makeTree(4, makeTree(1, makeTree(0, nil, nil), makeTree(2, nil, makeTree(3, nil, nil))), makeTree(6, makeTree(5, nil, nil), makeTree(7, nil, makeTree(8, nil, nil))))
	got := bstToGst(root)
	want := makeTree(30, makeTree(36, makeTree(36, nil, nil), makeTree(35, nil, makeTree(33, nil, nil))), makeTree(21, makeTree(26, nil, nil), makeTree(15, nil, makeTree(8, nil, nil))))
	if !sameBinaryTree(got, want) {
		t.Fatal("bstToGst() did not turn the example tree into a greater sum tree")
	}
	root = makeTree(0, nil, makeTree(1, nil, nil))
	got = bstToGst(root)
	want = makeTree(1, nil, makeTree(1, nil, nil))
	if !sameBinaryTree(got, want) {
		t.Fatal("bstToGst() did not update the two-node tree")
	}
}

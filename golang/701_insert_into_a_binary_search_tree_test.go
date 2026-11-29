package leetcode

import "testing"

func TestInsertIntoBSTExample(t *testing.T) {
	root := makeTree(4,
		makeTree(2, makeTree(1, nil, nil), makeTree(3, nil, nil)),
		makeTree(7, nil, nil),
	)
	want := makeTree(4,
		makeTree(2, makeTree(1, nil, nil), makeTree(3, nil, nil)),
		makeTree(7, makeTree(5, nil, nil), nil),
	)
	if !isSameTree(insertIntoBST(root, 5), want) {
		t.Fatal("insertIntoBST(5) does not match the inserted tree")
	}
	if !isSameTree(insertIntoBST(nil, 5), makeTree(5, nil, nil)) {
		t.Fatal("insertIntoBST on an empty tree does not match a single node")
	}
}

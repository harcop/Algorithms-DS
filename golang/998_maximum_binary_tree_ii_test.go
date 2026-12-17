package leetcode

import "testing"

func TestInsertIntoMaxTreeExamples(t *testing.T) {
	root := makeTree(4, makeTree(1, nil, nil), makeTree(3, makeTree(2, nil, nil), nil))
	got := insertIntoMaxTree(root, 5)
	want := makeTree(5, makeTree(4, makeTree(1, nil, nil), makeTree(3, makeTree(2, nil, nil), nil)), nil)
	if !sameBinaryTree(got, want) {
		t.Fatal("insertIntoMaxTree() did not place 5 above the original tree")
	}
	root = makeTree(5, makeTree(2, nil, makeTree(1, nil, nil)), makeTree(3, nil, nil))
	got = insertIntoMaxTree(root, 4)
	want = makeTree(5, makeTree(2, nil, makeTree(1, nil, nil)), makeTree(4, makeTree(3, nil, nil), nil))
	if !sameBinaryTree(got, want) {
		t.Fatal("insertIntoMaxTree() did not insert 4 on the right spine")
	}
}

func sameBinaryTree(a, b *TreeNode) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Val == b.Val && sameBinaryTree(a.Left, b.Left) && sameBinaryTree(a.Right, b.Right)
}

package leetcode

import "testing"

func TestIncreasingBSTExamples(t *testing.T) {
	root := makeTree(5, makeTree(1, nil, nil), makeTree(7, nil, nil))
	want := makeTree(1, nil, makeTree(5, nil, makeTree(7, nil, nil)))
	if !isSameTree(increasingBST(root), want) {
		t.Fatalf("increasingBST() built a different tree")
	}
	root = makeTree(5,
		makeTree(3, makeTree(2, makeTree(1, nil, nil), nil), makeTree(4, nil, nil)),
		makeTree(6, nil, makeTree(8, makeTree(7, nil, nil), makeTree(9, nil, nil))))
	want = orderedRightTree(1, 2, 3, 4, 5, 6, 7, 8, 9)
	if !isSameTree(increasingBST(root), want) {
		t.Fatalf("increasingBST() built a different tree")
	}
}

func orderedRightTree(values ...int) *TreeNode {
	dummy := &TreeNode{}
	tail := dummy
	for _, value := range values {
		tail.Right = &TreeNode{Val: value}
		tail = tail.Right
	}
	return dummy.Right
}

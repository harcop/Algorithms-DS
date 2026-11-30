package leetcode

import "testing"

func TestFindClosestLeafExamples(t *testing.T) {
	//      1
	//     / \
	//    2   3
	//   /
	//  4
	root := makeTree(1, makeTree(2, makeTree(4, nil, nil), nil), makeTree(3, nil, nil))
	if got := findClosestLeaf(root, 2); got != 4 {
		t.Fatalf("findClosestLeaf(2) = %d, want 4", got)
	}
	if got := findClosestLeaf(root, 1); got != 3 {
		t.Fatalf("findClosestLeaf(1) = %d, want 3", got)
	}
	if got := findClosestLeaf(makeTree(1, nil, nil), 1); got != 1 {
		t.Fatalf("findClosestLeaf(1) = %d, want 1", got)
	}
}

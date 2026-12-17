package leetcode

import "testing"

func TestVerticalTraversalExamples(t *testing.T) {
	root := makeTree(3,
		makeTree(9, nil, nil),
		makeTree(20, makeTree(15, nil, nil), makeTree(7, nil, nil)))
	got := verticalTraversal(root)
	want := [][]int{{9}, {3, 15}, {20}, {7}}
	if !sameRows(got, want) {
		t.Fatalf("verticalTraversal() = %v, want %v", got, want)
	}
	root = makeTree(1,
		makeTree(2, makeTree(4, nil, nil), makeTree(6, nil, nil)),
		makeTree(3, makeTree(5, nil, nil), makeTree(7, nil, nil)))
	got = verticalTraversal(root)
	want = [][]int{{4}, {2}, {1, 5, 6}, {3}, {7}}
	if !sameRows(got, want) {
		t.Fatalf("verticalTraversal() = %v, want %v", got, want)
	}
}

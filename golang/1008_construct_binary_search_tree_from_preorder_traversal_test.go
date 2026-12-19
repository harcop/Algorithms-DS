package leetcode

import "testing"

func TestBstFromPreorderExamples(t *testing.T) {
	got := bstFromPreorder([]int{8, 5, 1, 7, 10, 12})
	want := makeTree(8,
		makeTree(5, makeTree(1, nil, nil), makeTree(7, nil, nil)),
		makeTree(10, nil, makeTree(12, nil, nil)))
	if !sameBinaryTree(got, want) {
		t.Fatal("bstFromPreorder() did not rebuild the example tree")
	}
	got = bstFromPreorder([]int{1, 3})
	want = makeTree(1, nil, makeTree(3, nil, nil))
	if !sameBinaryTree(got, want) {
		t.Fatal("bstFromPreorder() did not place 3 to the right of 1")
	}
}

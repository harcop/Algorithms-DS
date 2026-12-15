package leetcode

import "testing"

func TestIsCompleteTreeExamples(t *testing.T) {
	root := makeTree(1,
		makeTree(2, makeTree(4, nil, nil), makeTree(5, nil, nil)),
		makeTree(3, makeTree(6, nil, nil), nil))
	if !isCompleteTree(root) {
		t.Fatal("isCompleteTree() = false, want true")
	}
	root = makeTree(1,
		makeTree(2, makeTree(4, nil, nil), makeTree(5, nil, nil)),
		makeTree(3, nil, makeTree(7, nil, nil)))
	if isCompleteTree(root) {
		t.Fatal("isCompleteTree() = true, want false")
	}
}

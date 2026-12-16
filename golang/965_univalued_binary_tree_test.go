package leetcode

import "testing"

func TestIsUnivalTreeExamples(t *testing.T) {
	root := makeTree(1,
		makeTree(1, makeTree(1, nil, nil), makeTree(1, nil, nil)),
		makeTree(1, nil, makeTree(1, nil, nil)))
	if !isUnivalTree(root) {
		t.Fatal("isUnivalTree() = false, want true")
	}
	root = makeTree(2,
		makeTree(2, makeTree(5, nil, nil), makeTree(2, nil, nil)),
		makeTree(2, nil, nil))
	if isUnivalTree(root) {
		t.Fatal("isUnivalTree() = true, want false")
	}
}

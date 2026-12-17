package leetcode

import "testing"

func TestIsCousinsExamples(t *testing.T) {
	root := makeTree(1, makeTree(2, makeTree(4, nil, nil), nil), makeTree(3, nil, nil))
	if isCousins(root, 4, 3) {
		t.Fatal("isCousins() = true, want false")
	}
	root = makeTree(1,
		makeTree(2, nil, makeTree(4, nil, nil)),
		makeTree(3, nil, makeTree(5, nil, nil)))
	if !isCousins(root, 5, 4) {
		t.Fatal("isCousins() = false, want true")
	}
}

package leetcode

import "testing"

func TestRemoveLeafNodesExamples(t *testing.T) {
	root := makeTree(1, makeTree(2, makeTree(2, nil, nil), nil), makeTree(3, makeTree(2, nil, nil), makeTree(4, nil, nil)))
	want := makeTree(1, nil, makeTree(3, nil, makeTree(4, nil, nil)))
	if got := removeLeafNodes(root, 2); !sameBinaryTree(got, want) {
		t.Fatal("removeLeafNodes() did not match the first example")
	}
	root = makeTree(1, makeTree(3, makeTree(3, nil, nil), makeTree(2, nil, nil)), makeTree(3, nil, nil))
	want = makeTree(1, makeTree(3, nil, makeTree(2, nil, nil)), nil)
	if got := removeLeafNodes(root, 3); !sameBinaryTree(got, want) {
		t.Fatal("removeLeafNodes() did not match the second example")
	}
	root = makeTree(1, makeTree(2, makeTree(2, makeTree(2, nil, nil), nil), nil), nil)
	want = makeTree(1, nil, nil)
	if got := removeLeafNodes(root, 2); !sameBinaryTree(got, want) {
		t.Fatal("removeLeafNodes() did not match the third example")
	}
}

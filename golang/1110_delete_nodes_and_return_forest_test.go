package leetcode

import "testing"

func TestDelNodesExamples(t *testing.T) {
	root := makeTree(1, makeTree(2, makeTree(4, nil, nil), makeTree(5, nil, nil)), makeTree(3, makeTree(6, nil, nil), makeTree(7, nil, nil)))
	got := delNodes(root, []int{3, 5})
	if !sameForest(got, []*TreeNode{
		makeTree(1, makeTree(2, makeTree(4, nil, nil), nil), nil),
		makeTree(6, nil, nil),
		makeTree(7, nil, nil),
	}) {
		t.Fatal("delNodes() did not return the expected forest")
	}
	root = makeTree(1, makeTree(2, nil, makeTree(3, nil, nil)), makeTree(4, nil, nil))
	got = delNodes(root, []int{3})
	if !sameForest(got, []*TreeNode{makeTree(1, makeTree(2, nil, nil), makeTree(4, nil, nil))}) {
		t.Fatal("delNodes() did not keep the remaining tree")
	}
}

func sameForest(got, want []*TreeNode) bool {
	if len(got) != len(want) {
		return false
	}
	used := make([]bool, len(want))
	for _, tree := range got {
		matched := false
		for i, expected := range want {
			if used[i] || !sameBinaryTree(tree, expected) {
				continue
			}
			used[i] = true
			matched = true
			break
		}
		if !matched {
			return false
		}
	}
	return true
}

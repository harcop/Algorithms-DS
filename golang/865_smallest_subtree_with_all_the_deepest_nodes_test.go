package leetcode

import "testing"

func TestSubtreeWithAllDeepestExamples(t *testing.T) {
	deep := makeTree(2, makeTree(7, nil, nil), makeTree(4, nil, nil))
	root := makeTree(3,
		makeTree(5, makeTree(6, nil, nil), deep),
		makeTree(1, makeTree(0, nil, nil), makeTree(8, nil, nil)))
	if !isSameTree(subtreeWithAllDeepest(root), deep) {
		t.Fatalf("subtreeWithAllDeepest() = %d, want 2", subtreeWithAllDeepest(root).Val)
	}
	root = makeTree(1, nil, nil)
	if !isSameTree(subtreeWithAllDeepest(root), root) {
		t.Fatalf("subtreeWithAllDeepest() = %d, want 1", subtreeWithAllDeepest(root).Val)
	}
	leaf := makeTree(2, nil, nil)
	root = makeTree(0, makeTree(1, nil, leaf), makeTree(3, nil, nil))
	if !isSameTree(subtreeWithAllDeepest(root), leaf) {
		t.Fatalf("subtreeWithAllDeepest() = %d, want 2", subtreeWithAllDeepest(root).Val)
	}
}

package leetcode

import "testing"

func TestMaxProductSplittedExamples(t *testing.T) {
	root := makeTree(1, makeTree(2, makeTree(4, nil, nil), makeTree(5, nil, nil)), makeTree(3, makeTree(6, nil, nil), nil))
	if got := maxProductSplitted(root); got != 110 {
		t.Fatalf("maxProductSplitted() = %d, want 110", got)
	}
	root = makeTree(1, nil, makeTree(2, makeTree(3, nil, nil), makeTree(4, makeTree(5, nil, nil), makeTree(6, nil, nil))))
	if got := maxProductSplitted(root); got != 90 {
		t.Fatalf("maxProductSplitted() = %d, want 90", got)
	}
}

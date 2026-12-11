package leetcode

import "testing"

func TestAllPossibleFBTExamples(t *testing.T) {
	trees := allPossibleFBT(7)
	if len(trees) != 5 {
		t.Fatalf("allPossibleFBT() has %d trees, want 5", len(trees))
	}
	trees = allPossibleFBT(3)
	want := makeTree(0, makeTree(0, nil, nil), makeTree(0, nil, nil))
	if len(trees) != 1 || !isSameTree(trees[0], want) {
		t.Fatalf("allPossibleFBT(3) built %d trees", len(trees))
	}
}

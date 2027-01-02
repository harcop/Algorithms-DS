package leetcode

import "testing"

func TestSumEvenGrandparentExamples(t *testing.T) {
	root := makeTree(6,
		makeTree(7, makeTree(2, makeTree(9, nil, nil), nil), makeTree(7, makeTree(1, nil, nil), makeTree(4, nil, nil))),
		makeTree(8, makeTree(1, nil, nil), makeTree(3, nil, makeTree(5, nil, nil))),
	)
	if got := sumEvenGrandparent(root); got != 18 {
		t.Fatalf("sumEvenGrandparent() = %d, want 18", got)
	}
	if got := sumEvenGrandparent(makeTree(1, nil, nil)); got != 0 {
		t.Fatalf("sumEvenGrandparent() = %d, want 0", got)
	}
}

package leetcode

import "testing"

func TestDeepestLeavesSumExamples(t *testing.T) {
	root := makeTree(1, makeTree(2, makeTree(4, makeTree(7, nil, nil), nil), makeTree(5, nil, nil)), makeTree(3, nil, makeTree(6, nil, makeTree(8, nil, nil))))
	if got := deepestLeavesSum(root); got != 15 {
		t.Fatalf("deepestLeavesSum() = %d, want 15", got)
	}
	root = makeTree(6, makeTree(7, makeTree(2, makeTree(9, nil, nil), nil), makeTree(7, makeTree(1, nil, nil), makeTree(4, nil, nil))), makeTree(8, makeTree(1, nil, nil), makeTree(3, nil, makeTree(5, nil, nil))))
	if got := deepestLeavesSum(root); got != 19 {
		t.Fatalf("deepestLeavesSum() = %d, want 19", got)
	}
}

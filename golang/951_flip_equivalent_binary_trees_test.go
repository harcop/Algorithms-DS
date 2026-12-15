package leetcode

import "testing"

func TestFlipEquivExamples(t *testing.T) {
	root1 := makeTree(1,
		makeTree(2, makeTree(4, nil, nil), makeTree(5, makeTree(7, nil, nil), makeTree(8, nil, nil))),
		makeTree(3, makeTree(6, nil, nil), nil))
	root2 := makeTree(1,
		makeTree(3, nil, makeTree(6, nil, nil)),
		makeTree(2, makeTree(4, nil, nil), makeTree(5, makeTree(8, nil, nil), makeTree(7, nil, nil))))
	if !flipEquiv(root1, root2) {
		t.Fatal("flipEquiv() = false, want true")
	}
	if flipEquiv(makeTree(1, makeTree(2, nil, nil), makeTree(3, nil, nil)), makeTree(1, makeTree(2, nil, nil), makeTree(4, nil, nil))) {
		t.Fatal("flipEquiv() = true, want false")
	}
}

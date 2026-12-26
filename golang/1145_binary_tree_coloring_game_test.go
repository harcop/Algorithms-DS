package leetcode

import "testing"

func TestBtreeGameWinningMoveExamples(t *testing.T) {
	root := makeTree(1,
		makeTree(2, makeTree(4, makeTree(8, nil, nil), makeTree(9, nil, nil)), makeTree(5, makeTree(10, nil, nil), makeTree(11, nil, nil))),
		makeTree(3, makeTree(6, nil, nil), makeTree(7, nil, nil)),
	)
	if !btreeGameWinningMove(root, 11, 3) {
		t.Fatal("btreeGameWinningMove() = false, want true")
	}
	if btreeGameWinningMove(makeTree(1, makeTree(2, nil, nil), makeTree(3, nil, nil)), 3, 1) {
		t.Fatal("btreeGameWinningMove() = true, want false")
	}
}

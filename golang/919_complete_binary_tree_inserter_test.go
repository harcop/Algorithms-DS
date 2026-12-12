package leetcode

import "testing"

func TestCBTInserterExample(t *testing.T) {
	tree := NewCBTInserter(makeTree(1, makeTree(2, nil, nil), nil))
	if got := tree.Insert(3); got != 1 {
		t.Fatalf("Insert(3) = %d, want 1", got)
	}
	if got := tree.Insert(4); got != 2 {
		t.Fatalf("Insert(4) = %d, want 2", got)
	}
	want := makeTree(1, makeTree(2, makeTree(4, nil, nil), nil), makeTree(3, nil, nil))
	if !isSameTree(tree.GetRoot(), want) {
		t.Fatal("GetRoot() built a different tree")
	}
}

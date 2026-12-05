package leetcode

import "testing"

func TestPruneTreeExamples(t *testing.T) {
	root := makeTree(1, nil, makeTree(0, makeTree(0, nil, nil), makeTree(1, nil, nil)))
	got := pruneTree(root)
	want := makeTree(1, nil, makeTree(0, nil, makeTree(1, nil, nil)))
	if !isSameTree(got, want) {
		t.Fatalf("pruneTree() = %s, want %s", tree2str(got), tree2str(want))
	}
	root = makeTree(1,
		makeTree(0, makeTree(0, nil, nil), makeTree(0, nil, nil)),
		makeTree(1, makeTree(0, nil, nil), makeTree(1, nil, nil)),
	)
	got = pruneTree(root)
	want = makeTree(1, nil, makeTree(1, nil, makeTree(1, nil, nil)))
	if !isSameTree(got, want) {
		t.Fatalf("pruneTree() = %s, want %s", tree2str(got), tree2str(want))
	}
}

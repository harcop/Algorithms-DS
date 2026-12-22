package leetcode

import "testing"

func TestSufficientSubsetExamples(t *testing.T) {
	root := makeTree(1,
		makeTree(2, makeTree(4, makeTree(8, nil, nil), makeTree(9, nil, nil)), makeTree(-99, makeTree(-99, nil, nil), makeTree(-99, nil, nil))),
		makeTree(3, makeTree(-99, makeTree(12, nil, nil), makeTree(13, nil, nil)), makeTree(7, makeTree(-99, nil, nil), makeTree(14, nil, nil))),
	)
	got := sufficientSubset(root, 1)
	want := makeTree(1,
		makeTree(2, makeTree(4, makeTree(8, nil, nil), makeTree(9, nil, nil)), nil),
		makeTree(3, nil, makeTree(7, nil, makeTree(14, nil, nil))),
	)
	if !sameBinaryTree(got, want) {
		t.Fatal("sufficientSubset() did not prune the first example tree")
	}

	root = makeTree(5,
		makeTree(4, makeTree(11, makeTree(7, nil, nil), makeTree(1, nil, nil)), nil),
		makeTree(8, makeTree(17, nil, nil), makeTree(4, makeTree(5, nil, nil), makeTree(3, nil, nil))),
	)
	got = sufficientSubset(root, 22)
	want = makeTree(5,
		makeTree(4, makeTree(11, makeTree(7, nil, nil), nil), nil),
		makeTree(8, makeTree(17, nil, nil), makeTree(4, makeTree(5, nil, nil), nil)),
	)
	if !sameBinaryTree(got, want) {
		t.Fatal("sufficientSubset() did not prune the second example tree")
	}

	root = makeTree(1, makeTree(2, makeTree(-5, nil, nil), nil), makeTree(-3, makeTree(4, nil, nil), nil))
	got = sufficientSubset(root, -1)
	want = makeTree(1, nil, makeTree(-3, makeTree(4, nil, nil), nil))
	if !sameBinaryTree(got, want) {
		t.Fatal("sufficientSubset() did not prune the third example tree")
	}
}

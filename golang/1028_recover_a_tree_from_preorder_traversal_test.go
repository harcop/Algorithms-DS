package leetcode

import "testing"

func TestRecoverFromPreorderExamples(t *testing.T) {
	got := recoverFromPreorder("1-2--3--4-5--6--7")
	want := makeTree(1,
		makeTree(2, makeTree(3, nil, nil), makeTree(4, nil, nil)),
		makeTree(5, makeTree(6, nil, nil), makeTree(7, nil, nil)))
	if !sameBinaryTree(got, want) {
		t.Fatal("recoverFromPreorder() did not rebuild the first example")
	}
	got = recoverFromPreorder("1-2--3---4-5--6---7")
	want = makeTree(1,
		makeTree(2, makeTree(3, makeTree(4, nil, nil), nil), nil),
		makeTree(5, makeTree(6, makeTree(7, nil, nil), nil), nil))
	if !sameBinaryTree(got, want) {
		t.Fatal("recoverFromPreorder() did not rebuild the second example")
	}
	got = recoverFromPreorder("1-401--349---90--88")
	want = makeTree(1, makeTree(401, makeTree(349, makeTree(90, nil, nil), nil), makeTree(88, nil, nil)), nil)
	if !sameBinaryTree(got, want) {
		t.Fatal("recoverFromPreorder() did not rebuild the third example")
	}
}

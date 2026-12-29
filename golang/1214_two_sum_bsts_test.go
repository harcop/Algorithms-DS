package leetcode

import "testing"

func TestTwoSumBSTsExamples(t *testing.T) {
	first := makeTree(2, makeTree(1, nil, nil), makeTree(4, nil, nil))
	second := makeTree(1, makeTree(0, nil, nil), makeTree(3, nil, nil))
	if !twoSumBSTs(first, second, 5) {
		t.Fatal("twoSumBSTs() = false, want true")
	}
	first = makeTree(0, makeTree(-10, nil, nil), makeTree(10, nil, nil))
	second = makeTree(5, makeTree(1, makeTree(0, nil, nil), makeTree(2, nil, nil)), makeTree(7, nil, nil))
	if twoSumBSTs(first, second, 18) {
		t.Fatal("twoSumBSTs() = true, want false")
	}
}

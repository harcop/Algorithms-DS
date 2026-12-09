package leetcode

import "testing"

func TestLeafSimilarExamples(t *testing.T) {
	first := makeTree(3,
		makeTree(5, makeTree(6, nil, nil), makeTree(2, makeTree(7, nil, nil), makeTree(4, nil, nil))),
		makeTree(1, makeTree(9, nil, nil), makeTree(8, nil, nil)))
	second := makeTree(3,
		makeTree(5, makeTree(6, nil, nil), makeTree(7, nil, nil)),
		makeTree(1, makeTree(4, nil, nil), makeTree(2, makeTree(9, nil, nil), makeTree(8, nil, nil))))
	if !leafSimilar(first, second) {
		t.Fatalf("leafSimilar() = false, want true")
	}
	if leafSimilar(makeTree(1, makeTree(2, nil, nil), makeTree(3, nil, nil)), makeTree(1, makeTree(3, nil, nil), makeTree(2, nil, nil))) {
		t.Fatalf("leafSimilar() = true, want false")
	}
}

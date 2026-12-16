package leetcode

import "testing"

func TestFlipMatchVoyageExamples(t *testing.T) {
	got := flipMatchVoyage(makeTree(1, makeTree(2, nil, nil), nil), []int{2, 1})
	if !sameInts(got, []int{-1}) {
		t.Fatalf("flipMatchVoyage() = %v, want [-1]", got)
	}
	got = flipMatchVoyage(makeTree(1, makeTree(2, nil, nil), makeTree(3, nil, nil)), []int{1, 3, 2})
	if !sameInts(got, []int{1}) {
		t.Fatalf("flipMatchVoyage() = %v, want [1]", got)
	}
	got = flipMatchVoyage(makeTree(1, makeTree(2, nil, nil), makeTree(3, nil, nil)), []int{1, 2, 3})
	if len(got) != 0 {
		t.Fatalf("flipMatchVoyage() = %v, want none", got)
	}
}

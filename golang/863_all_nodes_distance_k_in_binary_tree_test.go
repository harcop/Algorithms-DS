package leetcode

import (
	"sort"
	"testing"
)

func TestDistanceKExample(t *testing.T) {
	target := makeTree(5, makeTree(6, nil, nil), makeTree(2, makeTree(7, nil, nil), makeTree(4, nil, nil)))
	root := makeTree(3, target, makeTree(1, makeTree(0, nil, nil), makeTree(8, nil, nil)))
	got := distanceK(root, target, 2)
	sort.Ints(got)
	want := []int{1, 4, 7}
	if !sameInts(got, want) {
		t.Fatalf("distanceK() = %v, want %v", got, want)
	}
}

package leetcode

import "testing"

func TestMiddleNodeExamples(t *testing.T) {
	if got := linkedInts(middleNode(linkedFrom([]int{1, 2, 3, 4, 5}))); !sameInts(got, []int{3, 4, 5}) {
		t.Fatalf("middleNode() = %v, want [3 4 5]", got)
	}
	if got := linkedInts(middleNode(linkedFrom([]int{1, 2, 3, 4, 5, 6}))); !sameInts(got, []int{4, 5, 6}) {
		t.Fatalf("middleNode() = %v, want [4 5 6]", got)
	}
}

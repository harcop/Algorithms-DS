package leetcode

import "testing"

func TestRemoveZeroSumSublistsExamples(t *testing.T) {
	got := listToVec(removeZeroSumSublists(vecToList([]int{1, 2, -3, 3, 1})))
	if !sameInts(got, []int{3, 1}) && !sameInts(got, []int{1, 2, 1}) {
		t.Fatalf("removeZeroSumSublists() = %v, want [3 1] or [1 2 1]", got)
	}
	got = listToVec(removeZeroSumSublists(vecToList([]int{1, 2, 3, -3, 4})))
	if !sameInts(got, []int{1, 2, 4}) {
		t.Fatalf("removeZeroSumSublists() = %v, want [1 2 4]", got)
	}
	got = listToVec(removeZeroSumSublists(vecToList([]int{1, 2, 3, -3, -2})))
	if !sameInts(got, []int{1}) {
		t.Fatalf("removeZeroSumSublists() = %v, want [1]", got)
	}
}

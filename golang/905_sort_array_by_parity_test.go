package leetcode

import "testing"

func TestSortArrayByParityExamples(t *testing.T) {
	got := sortArrayByParity([]int{3, 1, 2, 4})
	if !sameInts(got, []int{2, 4, 3, 1}) {
		t.Fatalf("sortArrayByParity() = %v, want [2 4 3 1]", got)
	}
	got = sortArrayByParity([]int{0})
	if !sameInts(got, []int{0}) {
		t.Fatalf("sortArrayByParity() = %v, want [0]", got)
	}
}

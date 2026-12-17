package leetcode

import "testing"

func TestAddToArrayFormExamples(t *testing.T) {
	got := addToArrayForm([]int{1, 2, 0, 0}, 34)
	if !sameInts(got, []int{1, 2, 3, 4}) {
		t.Fatalf("addToArrayForm() = %v, want [1 2 3 4]", got)
	}
	got = addToArrayForm([]int{2, 7, 4}, 181)
	if !sameInts(got, []int{4, 5, 5}) {
		t.Fatalf("addToArrayForm() = %v, want [4 5 5]", got)
	}
	got = addToArrayForm([]int{9, 9, 9}, 1)
	if !sameInts(got, []int{1, 0, 0, 0}) {
		t.Fatalf("addToArrayForm() = %v, want [1 0 0 0]", got)
	}
}

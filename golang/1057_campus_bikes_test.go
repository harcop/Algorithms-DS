package leetcode

import "testing"

func TestAssignBikesExamples(t *testing.T) {
	got := assignBikes([][]int{{0, 0}, {2, 1}}, [][]int{{1, 2}, {3, 3}})
	if !sameInts(got, []int{1, 0}) {
		t.Fatalf("assignBikes() = %v, want [1 0]", got)
	}
	got = assignBikes([][]int{{0, 0}, {1, 1}, {2, 0}}, [][]int{{1, 0}, {2, 2}, {2, 1}})
	if !sameInts(got, []int{0, 2, 1}) {
		t.Fatalf("assignBikes() = %v, want [0 2 1]", got)
	}
}

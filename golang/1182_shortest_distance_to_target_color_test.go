package leetcode

import "testing"

func TestShortestDistanceColorExamples(t *testing.T) {
	got := shortestDistanceColor([]int{1, 1, 2, 1, 3, 2, 2, 3, 3}, [][]int{{1, 3}, {2, 2}, {6, 1}})
	if !sameInts(got, []int{3, 0, 3}) {
		t.Fatalf("shortestDistanceColor() = %v, want [3 0 3]", got)
	}
	got = shortestDistanceColor([]int{1, 2}, [][]int{{0, 3}})
	if !sameInts(got, []int{-1}) {
		t.Fatalf("shortestDistanceColor() = %v, want [-1]", got)
	}
}

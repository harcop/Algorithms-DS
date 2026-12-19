package leetcode

import "testing"

func TestGridIlluminationExamples(t *testing.T) {
	got := gridIllumination(5, [][]int{{0, 0}, {4, 4}}, [][]int{{1, 1}, {1, 0}})
	if !sameInts(got, []int{1, 0}) {
		t.Fatalf("gridIllumination() = %v, want [1 0]", got)
	}
	got = gridIllumination(5, [][]int{{0, 0}, {4, 4}}, [][]int{{1, 1}, {1, 1}})
	if !sameInts(got, []int{1, 1}) {
		t.Fatalf("gridIllumination() = %v, want [1 1]", got)
	}
	got = gridIllumination(5, [][]int{{0, 0}, {0, 4}}, [][]int{{0, 4}, {0, 1}, {1, 4}})
	if !sameInts(got, []int{1, 1, 0}) {
		t.Fatalf("gridIllumination() = %v, want [1 1 0]", got)
	}
}

package leetcode

import "testing"

func TestAllPathsSourceTargetExamples(t *testing.T) {
	got := allPathsSourceTarget([][]int{{1, 2}, {3}, {3}, {}})
	want := [][]int{{0, 1, 3}, {0, 2, 3}}
	if !sameMatrix(got, want) {
		t.Fatalf("allPathsSourceTarget() = %v, want %v", got, want)
	}
	got = allPathsSourceTarget([][]int{{4, 3, 1}, {3, 2, 4}, {3}, {4}, {}})
	want = [][]int{{0, 4}, {0, 3, 4}, {0, 1, 3, 4}, {0, 1, 2, 3, 4}, {0, 1, 4}}
	if !sameMatrix(got, want) {
		t.Fatalf("allPathsSourceTarget() = %v, want %v", got, want)
	}
}

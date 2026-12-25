package leetcode

import "testing"

func TestShortestAlternatingPathsExamples(t *testing.T) {
	if got := shortestAlternatingPaths(3, [][]int{{0, 1}, {1, 2}}, [][]int{}); !sameInts(got, []int{0, 1, -1}) {
		t.Fatalf("shortestAlternatingPaths() = %v, want [0 1 -1]", got)
	}
	if got := shortestAlternatingPaths(3, [][]int{{0, 1}}, [][]int{{2, 1}}); !sameInts(got, []int{0, 1, -1}) {
		t.Fatalf("shortestAlternatingPaths() = %v, want [0 1 -1]", got)
	}
}

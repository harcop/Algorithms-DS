package leetcode

import "testing"

func TestShortestPathLengthExamples(t *testing.T) {
	if got := shortestPathLength([][]int{{1, 2, 3}, {0}, {0}, {0}}); got != 4 {
		t.Fatalf("shortestPathLength() = %d, want 4", got)
	}
	graph := [][]int{{1}, {0, 2, 4}, {1, 3, 4}, {2}, {1, 2}}
	if got := shortestPathLength(graph); got != 4 {
		t.Fatalf("shortestPathLength() = %d, want 4", got)
	}
}

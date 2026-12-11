package leetcode

import "testing"

func TestReachableNodesExamples(t *testing.T) {
	edges := [][]int{{0, 1, 10}, {0, 2, 1}, {1, 2, 2}}
	if got := reachableNodes(edges, 6, 3); got != 13 {
		t.Fatalf("reachableNodes() = %d, want 13", got)
	}
	edges = [][]int{{0, 1, 4}, {1, 2, 6}, {0, 2, 8}, {1, 3, 1}}
	if got := reachableNodes(edges, 10, 4); got != 23 {
		t.Fatalf("reachableNodes() = %d, want 23", got)
	}
	edges = [][]int{{1, 2, 4}, {1, 4, 5}, {1, 3, 1}, {2, 3, 4}, {3, 4, 5}}
	if got := reachableNodes(edges, 17, 5); got != 1 {
		t.Fatalf("reachableNodes() = %d, want 1", got)
	}
}

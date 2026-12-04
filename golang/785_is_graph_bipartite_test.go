package leetcode

import "testing"

func TestIsBipartiteExamples(t *testing.T) {
	graph := [][]int{{1, 2, 3}, {0, 2}, {0, 1, 3}, {0, 2}}
	if isBipartite(graph) {
		t.Fatalf("isBipartite() = true, want false")
	}
	graph = [][]int{{1, 3}, {0, 2}, {1, 3}, {0, 2}}
	if !isBipartite(graph) {
		t.Fatalf("isBipartite() = false, want true")
	}
}

package leetcode

import "testing"

func TestEventualSafeNodesExamples(t *testing.T) {
	graph := [][]int{{1, 2}, {2, 3}, {5}, {0}, {5}, {}, {}}
	got := eventualSafeNodes(graph)
	want := []int{2, 4, 5, 6}
	if !sameInts(got, want) {
		t.Fatalf("eventualSafeNodes() = %v, want %v", got, want)
	}
	graph = [][]int{{1, 2, 3, 4}, {1, 2}, {3, 4}, {0, 4}, {}}
	got = eventualSafeNodes(graph)
	want = []int{4}
	if !sameInts(got, want) {
		t.Fatalf("eventualSafeNodes() = %v, want %v", got, want)
	}
}

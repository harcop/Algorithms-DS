package leetcode

import "testing"

func TestNumBusesToDestinationExamples(t *testing.T) {
	routes := [][]int{{1, 2, 7}, {3, 6, 7}}
	if got := numBusesToDestination(routes, 1, 6); got != 2 {
		t.Fatalf("numBusesToDestination() = %d, want 2", got)
	}
	routes = [][]int{{7, 12}, {4, 5, 15}, {6}, {15, 19}, {9, 12, 13}}
	if got := numBusesToDestination(routes, 15, 12); got != -1 {
		t.Fatalf("numBusesToDestination() = %d, want -1", got)
	}
}

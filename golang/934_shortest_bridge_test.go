package leetcode

import "testing"

func TestShortestBridgeExamples(t *testing.T) {
	if got := shortestBridge([][]int{{0, 1}, {1, 0}}); got != 1 {
		t.Fatalf("shortestBridge() = %d, want 1", got)
	}
	if got := shortestBridge([][]int{{0, 1, 0}, {0, 0, 0}, {0, 0, 1}}); got != 2 {
		t.Fatalf("shortestBridge() = %d, want 2", got)
	}
	grid := [][]int{
		{1, 1, 1, 1, 1},
		{1, 0, 0, 0, 1},
		{1, 0, 1, 0, 1},
		{1, 0, 0, 0, 1},
		{1, 1, 1, 1, 1},
	}
	if got := shortestBridge(grid); got != 1 {
		t.Fatalf("shortestBridge() = %d, want 1", got)
	}
}

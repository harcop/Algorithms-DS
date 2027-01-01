package leetcode

import "testing"

func TestShortestPathExamples(t *testing.T) {
	grid := [][]int{{0, 0, 0}, {1, 1, 0}, {0, 0, 0}, {0, 1, 1}, {0, 0, 0}}
	if got := shortestPath(grid, 1); got != 6 {
		t.Fatalf("shortestPath() = %d, want 6", got)
	}
	grid = [][]int{{0, 1, 1}, {1, 1, 1}, {1, 0, 0}}
	if got := shortestPath(grid, 1); got != -1 {
		t.Fatalf("shortestPath() = %d, want -1", got)
	}
}

package leetcode

import "testing"

func cloneGrid(grid [][]int) [][]int {
	out := make([][]int, len(grid))
	for i := range grid {
		out[i] = append([]int(nil), grid[i]...)
	}
	return out
}

func TestClosedIslandExamples(t *testing.T) {
	first := [][]int{
		{1, 1, 1, 1, 1, 1, 1, 0},
		{1, 0, 0, 0, 0, 1, 1, 0},
		{1, 0, 1, 0, 1, 1, 1, 0},
		{1, 0, 0, 0, 0, 1, 0, 1},
		{1, 1, 1, 1, 1, 1, 1, 0},
	}
	if got := closedIsland(cloneGrid(first)); got != 2 {
		t.Fatalf("closedIsland() = %d, want 2", got)
	}
	second := [][]int{{0, 0, 1, 0, 0}, {0, 1, 0, 1, 0}, {0, 1, 1, 1, 0}}
	if got := closedIsland(cloneGrid(second)); got != 1 {
		t.Fatalf("closedIsland() = %d, want 1", got)
	}
	third := [][]int{
		{1, 1, 1, 1, 1, 1, 1},
		{1, 0, 0, 0, 0, 0, 1},
		{1, 0, 1, 1, 1, 0, 1},
		{1, 0, 1, 0, 1, 0, 1},
		{1, 0, 1, 1, 1, 0, 1},
		{1, 0, 0, 0, 0, 0, 1},
		{1, 1, 1, 1, 1, 1, 1},
	}
	if got := closedIsland(cloneGrid(third)); got != 2 {
		t.Fatalf("closedIsland() = %d, want 2", got)
	}
}

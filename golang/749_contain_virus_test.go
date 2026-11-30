package leetcode

import "testing"

func TestContainVirusExamples(t *testing.T) {
	grid := [][]int{
		{0, 1, 0, 0, 0, 0, 0, 1},
		{0, 1, 0, 0, 0, 0, 0, 1},
		{0, 0, 0, 0, 0, 0, 0, 1},
		{0, 0, 0, 0, 0, 0, 0, 0},
	}
	if got := containVirus(grid); got != 10 {
		t.Fatalf("containVirus() = %d, want 10", got)
	}
	if got := containVirus([][]int{{1, 1, 1}, {1, 0, 1}, {1, 1, 1}}); got != 4 {
		t.Fatalf("containVirus() = %d, want 4", got)
	}
	grid = [][]int{
		{1, 1, 1, 0, 0, 0, 0, 0, 0},
		{1, 0, 1, 0, 1, 1, 1, 1, 1},
		{1, 1, 1, 0, 0, 0, 0, 0, 0},
	}
	if got := containVirus(grid); got != 13 {
		t.Fatalf("containVirus() = %d, want 13", got)
	}
}

package leetcode

import "testing"

func TestNumDistinctIslands2Examples(t *testing.T) {
	rotated := [][]int{
		{1, 1, 0, 0, 0},
		{1, 0, 0, 0, 0},
		{0, 0, 0, 0, 1},
		{0, 0, 0, 1, 1},
	}
	if got := numDistinctIslands2(rotated); got != 1 {
		t.Fatalf("numDistinctIslands2() = %d, want 1", got)
	}
	same := [][]int{
		{1, 1, 0, 0, 0},
		{1, 1, 0, 0, 0},
		{0, 0, 0, 1, 1},
		{0, 0, 0, 1, 1},
	}
	if got := numDistinctIslands2(same); got != 1 {
		t.Fatalf("numDistinctIslands2() = %d, want 1", got)
	}
}

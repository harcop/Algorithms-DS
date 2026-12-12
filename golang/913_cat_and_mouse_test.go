package leetcode

import "testing"

func TestCatMouseGameExamples(t *testing.T) {
	draw := catMouseGame([][]int{{2, 5}, {3}, {0, 4, 5}, {1, 4, 5}, {2, 3}, {0, 2, 3}})
	if draw != 0 {
		t.Fatalf("catMouseGame() = %d, want 0", draw)
	}
	mouse := catMouseGame([][]int{{1, 3}, {0}, {3}, {0, 2}})
	if mouse != 1 {
		t.Fatalf("catMouseGame() = %d, want 1", mouse)
	}
}

package leetcode

import "testing"

func TestOrangesRottingExamples(t *testing.T) {
	if got := orangesRotting([][]int{{2, 1, 1}, {1, 1, 0}, {0, 1, 1}}); got != 4 {
		t.Fatalf("orangesRotting() = %d, want 4", got)
	}
	if got := orangesRotting([][]int{{2, 1, 1}, {0, 1, 1}, {1, 0, 1}}); got != -1 {
		t.Fatalf("orangesRotting() = %d, want -1", got)
	}
	if got := orangesRotting([][]int{{0, 2}}); got != 0 {
		t.Fatalf("orangesRotting() = %d, want 0", got)
	}
}

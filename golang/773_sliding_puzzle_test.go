package leetcode

import "testing"

func TestSlidingPuzzleExamples(t *testing.T) {
	if got := slidingPuzzle([][]int{{1, 2, 3}, {4, 0, 5}}); got != 1 {
		t.Fatalf("slidingPuzzle() = %d, want 1", got)
	}
	if got := slidingPuzzle([][]int{{1, 2, 3}, {5, 4, 0}}); got != -1 {
		t.Fatalf("slidingPuzzle() = %d, want -1", got)
	}
	if got := slidingPuzzle([][]int{{4, 1, 2}, {5, 0, 3}}); got != 5 {
		t.Fatalf("slidingPuzzle() = %d, want 5", got)
	}
}

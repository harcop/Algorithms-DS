package leetcode

import "testing"

func TestFlipgameExamples(t *testing.T) {
	if got := flipgame([]int{1, 2, 4, 4, 7}, []int{1, 3, 4, 1, 3}); got != 2 {
		t.Fatalf("flipgame() = %d, want 2", got)
	}
	if got := flipgame([]int{1}, []int{1}); got != 0 {
		t.Fatalf("flipgame() = %d, want 0", got)
	}
}

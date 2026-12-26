package leetcode

import "testing"

func TestMovesToMakeZigzagExamples(t *testing.T) {
	if got := movesToMakeZigzag([]int{1, 2, 3}); got != 2 {
		t.Fatalf("movesToMakeZigzag() = %d, want 2", got)
	}
	if got := movesToMakeZigzag([]int{9, 6, 1, 6, 2}); got != 4 {
		t.Fatalf("movesToMakeZigzag() = %d, want 4", got)
	}
}

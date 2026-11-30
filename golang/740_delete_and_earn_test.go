package leetcode

import "testing"

func TestDeleteAndEarnExamples(t *testing.T) {
	if got := deleteAndEarn([]int{3, 4, 2}); got != 6 {
		t.Fatalf("deleteAndEarn() = %d, want 6", got)
	}
	if got := deleteAndEarn([]int{2, 2, 3, 3, 3, 4}); got != 9 {
		t.Fatalf("deleteAndEarn() = %d, want 9", got)
	}
}

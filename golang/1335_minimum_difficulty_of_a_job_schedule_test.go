package leetcode

import "testing"

func TestMinDifficultyExamples(t *testing.T) {
	if got := minDifficulty([]int{6, 5, 4, 3, 2, 1}, 2); got != 7 {
		t.Fatalf("minDifficulty() = %d, want 7", got)
	}
	if got := minDifficulty([]int{9, 9, 9}, 4); got != -1 {
		t.Fatalf("minDifficulty() = %d, want -1", got)
	}
	if got := minDifficulty([]int{1, 1, 1}, 3); got != 3 {
		t.Fatalf("minDifficulty() = %d, want 3", got)
	}
}

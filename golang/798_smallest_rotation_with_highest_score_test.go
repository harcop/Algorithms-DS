package leetcode

import "testing"

func TestBestRotationExamples(t *testing.T) {
	if got := bestRotation([]int{2, 3, 1, 4, 0}); got != 3 {
		t.Fatalf("bestRotation() = %d, want 3", got)
	}
	if got := bestRotation([]int{1, 3, 0, 2, 4}); got != 0 {
		t.Fatalf("bestRotation() = %d, want 0", got)
	}
}

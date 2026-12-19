package leetcode

import "testing"

func TestMinDominoRotationsExamples(t *testing.T) {
	if got := minDominoRotations([]int{2, 1, 2, 4, 2, 2}, []int{5, 2, 6, 2, 3, 2}); got != 2 {
		t.Fatalf("minDominoRotations() = %d, want 2", got)
	}
	if got := minDominoRotations([]int{3, 5, 1, 2, 3}, []int{3, 6, 3, 3, 4}); got != -1 {
		t.Fatalf("minDominoRotations() = %d, want -1", got)
	}
}

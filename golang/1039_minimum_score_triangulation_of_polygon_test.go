package leetcode

import "testing"

func TestMinScoreTriangulationExamples(t *testing.T) {
	if got := minScoreTriangulation([]int{1, 2, 3}); got != 6 {
		t.Fatalf("minScoreTriangulation() = %d, want 6", got)
	}
	if got := minScoreTriangulation([]int{3, 7, 4, 5}); got != 144 {
		t.Fatalf("minScoreTriangulation() = %d, want 144", got)
	}
	if got := minScoreTriangulation([]int{1, 3, 1, 4, 1, 5}); got != 13 {
		t.Fatalf("minScoreTriangulation() = %d, want 13", got)
	}
}

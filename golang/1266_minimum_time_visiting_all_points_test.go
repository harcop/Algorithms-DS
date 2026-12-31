package leetcode

import "testing"

func TestMinTimeToVisitAllPointsExamples(t *testing.T) {
	if got := minTimeToVisitAllPoints([][]int{{1, 1}, {3, 4}, {-1, 0}}); got != 7 {
		t.Fatalf("minTimeToVisitAllPoints() = %d, want 7", got)
	}
	if got := minTimeToVisitAllPoints([][]int{{3, 2}, {-2, 2}}); got != 5 {
		t.Fatalf("minTimeToVisitAllPoints() = %d, want 5", got)
	}
}

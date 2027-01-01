package leetcode

import "testing"

func TestRemoveCoveredIntervalsExamples(t *testing.T) {
	if got := removeCoveredIntervals([][]int{{1, 4}, {3, 6}, {2, 8}}); got != 2 {
		t.Fatalf("removeCoveredIntervals() = %d, want 2", got)
	}
	if got := removeCoveredIntervals([][]int{{1, 4}, {2, 3}}); got != 1 {
		t.Fatalf("removeCoveredIntervals() = %d, want 1", got)
	}
}

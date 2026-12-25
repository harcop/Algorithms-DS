package leetcode

import "testing"

func TestMinimumSemestersExamples(t *testing.T) {
	if got := minimumSemesters(3, [][]int{{1, 3}, {2, 3}}); got != 2 {
		t.Fatalf("minimumSemesters() = %d, want 2", got)
	}
	if got := minimumSemesters(3, [][]int{{1, 2}, {2, 3}, {3, 1}}); got != -1 {
		t.Fatalf("minimumSemesters() = %d, want -1", got)
	}
}

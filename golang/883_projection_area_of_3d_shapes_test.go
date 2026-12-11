package leetcode

import "testing"

func TestProjectionAreaExamples(t *testing.T) {
	if got := projectionArea([][]int{{1, 2}, {3, 4}}); got != 17 {
		t.Fatalf("projectionArea() = %d, want 17", got)
	}
	if got := projectionArea([][]int{{2}}); got != 5 {
		t.Fatalf("projectionArea() = %d, want 5", got)
	}
	if got := projectionArea([][]int{{1, 0}, {0, 2}}); got != 8 {
		t.Fatalf("projectionArea() = %d, want 8", got)
	}
}

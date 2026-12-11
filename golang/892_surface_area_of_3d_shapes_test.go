package leetcode

import "testing"

func TestSurfaceAreaExamples(t *testing.T) {
	if got := surfaceArea([][]int{{1, 2}, {3, 4}}); got != 34 {
		t.Fatalf("surfaceArea() = %d, want 34", got)
	}
	if got := surfaceArea([][]int{{1, 1, 1}, {1, 0, 1}, {1, 1, 1}}); got != 32 {
		t.Fatalf("surfaceArea() = %d, want 32", got)
	}
	if got := surfaceArea([][]int{{2, 2, 2}, {2, 1, 2}, {2, 2, 2}}); got != 46 {
		t.Fatalf("surfaceArea() = %d, want 46", got)
	}
}

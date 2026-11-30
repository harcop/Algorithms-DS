package leetcode

import "testing"

func TestPivotIndexExamples(t *testing.T) {
	if got := pivotIndex([]int{1, 7, 3, 6, 5, 6}); got != 3 {
		t.Fatalf("pivotIndex() = %d, want 3", got)
	}
	if got := pivotIndex([]int{1, 2, 3}); got != -1 {
		t.Fatalf("pivotIndex() = %d, want -1", got)
	}
	if got := pivotIndex([]int{2, 1, -1}); got != 0 {
		t.Fatalf("pivotIndex() = %d, want 0", got)
	}
}

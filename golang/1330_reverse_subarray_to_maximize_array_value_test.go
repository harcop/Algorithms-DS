package leetcode

import "testing"

func TestMaxValueAfterReverseExamples(t *testing.T) {
	if got := maxValueAfterReverse([]int{2, 3, 1, 5, 4}); got != 10 {
		t.Fatalf("maxValueAfterReverse() = %d, want 10", got)
	}
	if got := maxValueAfterReverse([]int{2, 4, 9, 24, 2, 1, 10}); got != 68 {
		t.Fatalf("maxValueAfterReverse() = %d, want 68", got)
	}
}

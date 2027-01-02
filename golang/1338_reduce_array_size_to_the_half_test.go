package leetcode

import "testing"

func TestMinSetSizeExamples(t *testing.T) {
	if got := minSetSize([]int{3, 3, 3, 3, 5, 5, 5, 2, 2, 7}); got != 2 {
		t.Fatalf("minSetSize() = %d, want 2", got)
	}
	if got := minSetSize([]int{7, 7, 7, 7, 7, 7}); got != 1 {
		t.Fatalf("minSetSize() = %d, want 1", got)
	}
}

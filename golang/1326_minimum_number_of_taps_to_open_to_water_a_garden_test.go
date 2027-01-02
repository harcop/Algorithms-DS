package leetcode

import "testing"

func TestMinTapsExamples(t *testing.T) {
	if got := minTaps(5, []int{3, 4, 1, 1, 0, 0}); got != 1 {
		t.Fatalf("minTaps() = %d, want 1", got)
	}
	if got := minTaps(3, []int{0, 0, 0, 0}); got != -1 {
		t.Fatalf("minTaps() = %d, want -1", got)
	}
}

package leetcode

import "testing"

func TestLargestTimeFromDigitsExamples(t *testing.T) {
	if got := largestTimeFromDigits([]int{1, 2, 3, 4}); got != "23:41" {
		t.Fatalf("largestTimeFromDigits() = %q, want 23:41", got)
	}
	if got := largestTimeFromDigits([]int{5, 5, 5, 5}); got != "" {
		t.Fatalf("largestTimeFromDigits() = %q, want empty", got)
	}
	if got := largestTimeFromDigits([]int{0, 0, 0, 0}); got != "00:00" {
		t.Fatalf("largestTimeFromDigits() = %q, want 00:00", got)
	}
}

package leetcode

import "testing"

func TestPeakIndexInMountainArrayExamples(t *testing.T) {
	if got := peakIndexInMountainArray([]int{0, 1, 0}); got != 1 {
		t.Fatalf("peakIndexInMountainArray() = %d, want 1", got)
	}
	if got := peakIndexInMountainArray([]int{0, 2, 1, 0}); got != 1 {
		t.Fatalf("peakIndexInMountainArray() = %d, want 1", got)
	}
	if got := peakIndexInMountainArray([]int{0, 10, 5, 2}); got != 1 {
		t.Fatalf("peakIndexInMountainArray() = %d, want 1", got)
	}
}

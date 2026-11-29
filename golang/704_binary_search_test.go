package leetcode

import "testing"

func TestBinarySearchExamples(t *testing.T) {
	nums := []int{-1, 0, 3, 5, 9, 12}
	if got := binarySearch(nums, 9); got != 4 {
		t.Fatalf("binarySearch(9) = %d, want 4", got)
	}
	if got := binarySearch(nums, 2); got != -1 {
		t.Fatalf("binarySearch(2) = %d, want -1", got)
	}
}

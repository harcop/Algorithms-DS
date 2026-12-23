package leetcode

import "testing"

func TestLargestValsFromLabelsExamples(t *testing.T) {
	if got := largestValsFromLabels([]int{5, 4, 3, 2, 1}, []int{1, 1, 2, 2, 3}, 3, 1); got != 9 {
		t.Fatalf("largestValsFromLabels() = %d, want 9", got)
	}
	if got := largestValsFromLabels([]int{5, 4, 3, 2, 1}, []int{1, 3, 3, 3, 2}, 3, 2); got != 12 {
		t.Fatalf("largestValsFromLabels() = %d, want 12", got)
	}
	if got := largestValsFromLabels([]int{9, 8, 8, 7, 6}, []int{0, 0, 0, 1, 1}, 3, 1); got != 16 {
		t.Fatalf("largestValsFromLabels() = %d, want 16", got)
	}
}

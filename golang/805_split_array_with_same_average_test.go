package leetcode

import "testing"

func TestSplitArraySameAverageExamples(t *testing.T) {
	if !splitArraySameAverage([]int{1, 2, 3, 4, 5, 6, 7, 8}) {
		t.Fatalf("splitArraySameAverage() = false, want true")
	}
	if splitArraySameAverage([]int{3, 1}) {
		t.Fatalf("splitArraySameAverage() = true, want false")
	}
}

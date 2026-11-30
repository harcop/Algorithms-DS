package leetcode

import "testing"

func TestIntersectionSizeTwoExamples(t *testing.T) {
	intervals := [][]int{{1, 3}, {1, 4}, {2, 5}, {3, 5}}
	if got := intersectionSizeTwo(intervals); got != 3 {
		t.Fatalf("intersectionSizeTwo() = %d, want 3", got)
	}
	intervals = [][]int{{1, 2}, {2, 3}, {2, 4}, {4, 5}}
	if got := intersectionSizeTwo(intervals); got != 5 {
		t.Fatalf("intersectionSizeTwo() = %d, want 5", got)
	}
}

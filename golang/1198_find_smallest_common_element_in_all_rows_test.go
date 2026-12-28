package leetcode

import "testing"

func TestSmallestCommonElementExamples(t *testing.T) {
	if got := smallestCommonElement([][]int{{1, 2, 3, 4, 5}, {2, 4, 5, 8, 10}, {3, 5, 7, 9, 11}, {1, 3, 5, 7, 9}}); got != 5 {
		t.Fatalf("smallestCommonElement() = %d, want 5", got)
	}
	if got := smallestCommonElement([][]int{{1, 2, 3}, {2, 3, 4}, {2, 3, 5}}); got != 2 {
		t.Fatalf("smallestCommonElement() = %d, want 2", got)
	}
	if got := smallestCommonElement([][]int{{1, 2}, {3, 4}}); got != -1 {
		t.Fatalf("smallestCommonElement() = %d, want -1", got)
	}
}

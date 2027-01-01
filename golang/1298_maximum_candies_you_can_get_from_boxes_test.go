package leetcode

import "testing"

func TestMaxCandiesExamples(t *testing.T) {
	got := maxCandies([]int{1, 0, 1, 0}, []int{7, 5, 4, 100}, [][]int{{}, {}, {1}, {}}, [][]int{{1, 2}, {3}, {}, {}}, []int{0})
	if got != 16 {
		t.Fatalf("maxCandies() = %d, want 16", got)
	}
	got = maxCandies([]int{1, 0, 0, 0, 0, 0}, []int{1, 1, 1, 1, 1, 1}, [][]int{{1, 2, 3, 4, 5}, {}, {}, {}, {}, {}}, [][]int{{1, 2, 3, 4, 5}, {}, {}, {}, {}, {}}, []int{0})
	if got != 6 {
		t.Fatalf("maxCandies() = %d, want 6", got)
	}
}

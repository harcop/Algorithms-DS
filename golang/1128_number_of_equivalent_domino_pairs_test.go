package leetcode

import "testing"

func TestNumEquivDominoPairsExamples(t *testing.T) {
	if got := numEquivDominoPairs([][]int{{1, 2}, {2, 1}, {3, 4}, {5, 6}}); got != 1 {
		t.Fatalf("numEquivDominoPairs() = %d, want 1", got)
	}
	if got := numEquivDominoPairs([][]int{{1, 2}, {1, 2}, {1, 1}, {1, 2}, {2, 2}}); got != 3 {
		t.Fatalf("numEquivDominoPairs() = %d, want 3", got)
	}
}

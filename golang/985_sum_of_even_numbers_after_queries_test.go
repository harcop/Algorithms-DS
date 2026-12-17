package leetcode

import "testing"

func TestSumEvenAfterQueriesExample(t *testing.T) {
	got := sumEvenAfterQueries([]int{1, 2, 3, 4}, [][]int{{1, 0}, {-3, 1}, {-4, 0}, {2, 3}})
	if !sameInts(got, []int{8, 6, 2, 4}) {
		t.Fatalf("sumEvenAfterQueries() = %v, want [8 6 2 4]", got)
	}
}

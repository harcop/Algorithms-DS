package leetcode

import "testing"

func TestXorQueriesExamples(t *testing.T) {
	if got := xorQueries([]int{1, 3, 4, 8}, [][]int{{0, 1}, {1, 2}, {0, 3}, {3, 3}}); !sameInts(got, []int{2, 7, 14, 8}) {
		t.Fatalf("xorQueries() = %v, want [2 7 14 8]", got)
	}
	if got := xorQueries([]int{4, 8, 2, 10}, [][]int{{2, 3}, {1, 3}, {0, 0}, {0, 3}}); !sameInts(got, []int{8, 0, 4, 4}) {
		t.Fatalf("xorQueries() = %v, want [8 0 4 4]", got)
	}
}

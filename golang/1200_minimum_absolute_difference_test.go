package leetcode

import "testing"

func TestMinimumAbsDifferenceExamples(t *testing.T) {
	cases := []struct {
		arr  []int
		want [][]int
	}{
		{[]int{4, 2, 1, 3}, [][]int{{1, 2}, {2, 3}, {3, 4}}},
		{[]int{1, 3, 6, 10, 15}, [][]int{{1, 3}}},
		{[]int{3, 8, -10, 23, 19, -4, -14, 27}, [][]int{{-14, -10}, {19, 23}, {23, 27}}},
	}
	for _, c := range cases {
		if got := minimumAbsDifference(c.arr); !sameRows(got, c.want) {
			t.Fatalf("minimumAbsDifference(%v) = %v, want %v", c.arr, got, c.want)
		}
	}
}

package leetcode

import "testing"

func TestMaximumSumExamples(t *testing.T) {
	cases := []struct {
		arr  []int
		want int
	}{
		{[]int{1, -2, 0, 3}, 4},
		{[]int{1, -2, -2, 3}, 3},
		{[]int{-1, -1, -1, -1}, -1},
		{[]int{-5}, -5},
	}
	for _, c := range cases {
		if got := maximumSum(c.arr); got != c.want {
			t.Fatalf("maximumSum(%v) = %d, want %d", c.arr, got, c.want)
		}
	}
}

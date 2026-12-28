package leetcode

import "testing"

func TestKConcatenationMaxSumExamples(t *testing.T) {
	cases := []struct {
		arr     []int
		k, want int
	}{
		{[]int{1, 2}, 3, 9},
		{[]int{1, -2, 1}, 5, 2},
		{[]int{-1, -2}, 7, 0},
		{[]int{1, -2, 1}, 1, 1},
	}
	for _, c := range cases {
		if got := kConcatenationMaxSum(c.arr, c.k); got != c.want {
			t.Fatalf("kConcatenationMaxSum(%v, %d) = %d, want %d", c.arr, c.k, got, c.want)
		}
	}
}

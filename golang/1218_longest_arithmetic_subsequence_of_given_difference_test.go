package leetcode

import "testing"

func TestLongestSubsequenceExamples(t *testing.T) {
	cases := []struct {
		arr        []int
		difference int
		want       int
	}{
		{[]int{1, 2, 3, 4}, 1, 4},
		{[]int{1, 3, 5, 7}, 1, 1},
		{[]int{1, 5, 7, 8, 5, 3, 4, 2, 1}, -2, 4},
	}
	for _, c := range cases {
		if got := longestSubsequence(c.arr, c.difference); got != c.want {
			t.Fatalf("longestSubsequence(%v, %d) = %d, want %d", c.arr, c.difference, got, c.want)
		}
	}
}

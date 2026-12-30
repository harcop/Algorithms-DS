package leetcode

import "testing"

func TestNumberOfSubarraysExamples(t *testing.T) {
	cases := []struct {
		nums []int
		k    int
		want int
	}{
		{[]int{1, 1, 2, 1, 1}, 3, 2},
		{[]int{2, 4, 6}, 1, 0},
		{[]int{2, 2, 2, 1, 2, 2, 1, 2, 2, 2}, 2, 16},
	}
	for _, c := range cases {
		if got := numberOfSubarrays(c.nums, c.k); got != c.want {
			t.Fatalf("numberOfSubarrays(%v, %d) = %d, want %d", c.nums, c.k, got, c.want)
		}
	}
}

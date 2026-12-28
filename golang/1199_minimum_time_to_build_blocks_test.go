package leetcode

import "testing"

func TestMinBuildTimeExamples(t *testing.T) {
	cases := []struct {
		blocks      []int
		split, want int
	}{
		{[]int{1}, 1, 1},
		{[]int{1, 2}, 5, 7},
		{[]int{1, 2, 3}, 1, 4},
	}
	for _, c := range cases {
		if got := minBuildTime(c.blocks, c.split); got != c.want {
			t.Fatalf("minBuildTime(%v, %d) = %d, want %d", c.blocks, c.split, got, c.want)
		}
	}
}

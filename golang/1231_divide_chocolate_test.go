package leetcode

import "testing"

func TestMaximizeSweetnessExamples(t *testing.T) {
	cases := []struct {
		sweetness []int
		k         int
		want      int
	}{
		{[]int{1, 2, 3, 4, 5, 6, 7, 8, 9}, 5, 6},
		{[]int{5, 6, 7, 8, 9, 1, 2, 3, 4}, 8, 1},
		{[]int{1, 2, 2, 1, 2, 2, 1, 2, 2}, 2, 5},
	}
	for _, c := range cases {
		if got := maximizeSweetness(c.sweetness, c.k); got != c.want {
			t.Fatalf("maximizeSweetness(%v, %d) = %d, want %d", c.sweetness, c.k, got, c.want)
		}
	}
}

package leetcode

import "testing"

func TestMakeArrayIncreasingExamples(t *testing.T) {
	arr1 := []int{1, 5, 3, 6, 7}
	cases := []struct {
		arr2 []int
		want int
	}{
		{[]int{1, 3, 2, 4}, 1},
		{[]int{4, 3, 1}, 2},
		{[]int{1, 6, 3, 3}, -1},
	}
	for _, c := range cases {
		if got := makeArrayIncreasing(arr1, c.arr2); got != c.want {
			t.Fatalf("makeArrayIncreasing(%v) = %d, want %d", c.arr2, got, c.want)
		}
	}
}

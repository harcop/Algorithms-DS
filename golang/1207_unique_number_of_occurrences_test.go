package leetcode

import "testing"

func TestUniqueOccurrencesExamples(t *testing.T) {
	cases := []struct {
		arr  []int
		want bool
	}{
		{[]int{1, 2, 2, 1, 1, 3}, true},
		{[]int{1, 2}, false},
		{[]int{-3, 0, 1, -3, 1, 1, 1, -3, 10, 0}, true},
	}
	for _, c := range cases {
		if got := uniqueOccurrences(c.arr); got != c.want {
			t.Fatalf("uniqueOccurrences(%v) = %v, want %v", c.arr, got, c.want)
		}
	}
}

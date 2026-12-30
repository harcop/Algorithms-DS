package leetcode

import "testing"

func TestMaxLengthExamples(t *testing.T) {
	cases := []struct {
		arr  []string
		want int
	}{
		{[]string{"un", "iq", "ue"}, 4},
		{[]string{"cha", "r", "act", "ers"}, 6},
		{[]string{"abcdefghijklmnopqrstuvwxyz"}, 26},
	}
	for _, c := range cases {
		if got := maxLength(c.arr); got != c.want {
			t.Fatalf("maxLength(%v) = %d, want %d", c.arr, got, c.want)
		}
	}
}

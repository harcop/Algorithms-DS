package leetcode

import "testing"

func TestBalancedStringSplitExamples(t *testing.T) {
	cases := []struct {
		s    string
		want int
	}{
		{"RLRRLLRLRL", 4},
		{"RLRRRLLRLL", 2},
		{"LLLLRRRR", 1},
	}
	for _, c := range cases {
		if got := balancedStringSplit(c.s); got != c.want {
			t.Fatalf("balancedStringSplit(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}

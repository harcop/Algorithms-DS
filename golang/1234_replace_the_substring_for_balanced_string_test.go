package leetcode

import "testing"

func TestBalancedStringExamples(t *testing.T) {
	cases := []struct {
		s    string
		want int
	}{
		{"QWER", 0},
		{"QQWE", 1},
		{"QQQW", 2},
		{"QQQQ", 3},
	}
	for _, c := range cases {
		if got := balancedString(c.s); got != c.want {
			t.Fatalf("balancedString(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}

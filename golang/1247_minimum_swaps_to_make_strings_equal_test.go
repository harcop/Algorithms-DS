package leetcode

import "testing"

func TestMinimumSwapExamples(t *testing.T) {
	cases := []struct {
		s1, s2 string
		want   int
	}{
		{"xx", "yy", 1},
		{"xy", "yx", 2},
		{"xx", "xy", -1},
	}
	for _, c := range cases {
		if got := minimumSwap(c.s1, c.s2); got != c.want {
			t.Fatalf("minimumSwap(%q, %q) = %d, want %d", c.s1, c.s2, got, c.want)
		}
	}
}

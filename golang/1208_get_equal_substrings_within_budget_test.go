package leetcode

import "testing"

func TestEqualSubstringExamples(t *testing.T) {
	cases := []struct {
		s, t    string
		maxCost int
		want    int
	}{
		{"abcd", "bcdf", 3, 3},
		{"abcd", "cdef", 3, 1},
		{"abcd", "acde", 0, 1},
	}
	for _, c := range cases {
		if got := equalSubstring(c.s, c.t, c.maxCost); got != c.want {
			t.Fatalf("equalSubstring(%q, %q, %d) = %d, want %d", c.s, c.t, c.maxCost, got, c.want)
		}
	}
}

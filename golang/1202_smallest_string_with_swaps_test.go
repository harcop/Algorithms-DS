package leetcode

import "testing"

func TestSmallestStringWithSwapsExamples(t *testing.T) {
	cases := []struct {
		s     string
		pairs [][]int
		want  string
	}{
		{"dcab", [][]int{{0, 3}, {1, 2}}, "bacd"},
		{"dcab", [][]int{{0, 3}, {1, 2}, {0, 2}}, "abcd"},
		{"cba", [][]int{{0, 1}, {1, 2}}, "abc"},
	}
	for _, c := range cases {
		if got := smallestStringWithSwaps(c.s, c.pairs); got != c.want {
			t.Fatalf("smallestStringWithSwaps(%q) = %q, want %q", c.s, got, c.want)
		}
	}
}

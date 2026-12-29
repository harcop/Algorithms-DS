package leetcode

import "testing"

func TestRemoveAdjacentDuplicatesKExamples(t *testing.T) {
	cases := []struct {
		s    string
		k    int
		want string
	}{
		{"abcd", 2, "abcd"},
		{"deeedbbcccbdaa", 3, "aa"},
		{"pbbcggttciiippooaais", 2, "ps"},
	}
	for _, c := range cases {
		if got := removeAdjacentDuplicatesK(c.s, c.k); got != c.want {
			t.Fatalf("removeAdjacentDuplicatesK(%q, %d) = %q, want %q", c.s, c.k, got, c.want)
		}
	}
}

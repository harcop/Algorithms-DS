package leetcode

import "testing"

func TestNextGreatestLetterExamples(t *testing.T) {
	letters := []byte{'c', 'f', 'j'}
	cases := []struct {
		target byte
		want   byte
	}{
		{'a', 'c'},
		{'c', 'f'},
		{'d', 'f'},
		{'j', 'c'},
	}
	for _, tc := range cases {
		if got := nextGreatestLetter(letters, tc.target); got != tc.want {
			t.Fatalf("nextGreatestLetter(%q) = %q, want %q", tc.target, got, tc.want)
		}
	}
}

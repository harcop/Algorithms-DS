package leetcode

import "testing"

func TestFindReplaceStringExamples(t *testing.T) {
	got := findReplaceString("abcd", []int{0, 2}, []string{"a", "cd"}, []string{"eee", "ffff"})
	if got != "eeebffff" {
		t.Fatalf("findReplaceString() = %q, want eeebffff", got)
	}
	got = findReplaceString("abcd", []int{0, 2}, []string{"ab", "ec"}, []string{"eee", "ffff"})
	if got != "eeecd" {
		t.Fatalf("findReplaceString() = %q, want eeecd", got)
	}
}

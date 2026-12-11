package leetcode

import "testing"

func TestNumSpecialEquivGroupsExamples(t *testing.T) {
	words := []string{"abcd", "cdab", "cbad", "xyzz", "zzxy", "zzyx"}
	if got := numSpecialEquivGroups(words); got != 3 {
		t.Fatalf("numSpecialEquivGroups() = %d, want 3", got)
	}
	words = []string{"abc", "acb", "bac", "bca", "cab", "cba"}
	if got := numSpecialEquivGroups(words); got != 3 {
		t.Fatalf("numSpecialEquivGroups() = %d, want 3", got)
	}
}

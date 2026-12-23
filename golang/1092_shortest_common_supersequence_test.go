package leetcode

import "testing"

func TestShortestCommonSupersequenceExamples(t *testing.T) {
	if got := shortestCommonSupersequence("abac", "cab"); !validSupersequence(got, "abac", "cab", 5) {
		t.Fatalf("shortestCommonSupersequence() = %q, want a shortest common supersequence", got)
	}
	if got := shortestCommonSupersequence("aaaaaaaa", "aaaaaaaa"); got != "aaaaaaaa" {
		t.Fatalf("shortestCommonSupersequence() = %q, want aaaaaaaa", got)
	}
}

func validSupersequence(got, first, second string, wantLen int) bool {
	return len(got) == wantLen && isSubsequence(first, got) && isSubsequence(second, got)
}

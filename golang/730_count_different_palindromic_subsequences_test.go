package leetcode

import "testing"

func TestCountPalindromicSubsequencesExamples(t *testing.T) {
	if got := countPalindromicSubsequences("bccb"); got != 6 {
		t.Fatalf("countPalindromicSubsequences(bccb) = %d, want 6", got)
	}
	got := countPalindromicSubsequences("abcdabcdabcdabcdabcdabcdabcdabcddcbadcbadcbadcbadcbadcbadcbadcba")
	if got != 104860361 {
		t.Fatalf("countPalindromicSubsequences() = %d, want 104860361", got)
	}
}

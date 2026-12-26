package leetcode

import "testing"

func TestLongestCommonSubsequenceExamples(t *testing.T) {
	if got := longestCommonSubsequence("abcde", "ace"); got != 3 {
		t.Fatalf("longestCommonSubsequence() = %d, want 3", got)
	}
	if got := longestCommonSubsequence("abc", "abc"); got != 3 {
		t.Fatalf("longestCommonSubsequence() = %d, want 3", got)
	}
	if got := longestCommonSubsequence("abc", "def"); got != 0 {
		t.Fatalf("longestCommonSubsequence() = %d, want 0", got)
	}
}

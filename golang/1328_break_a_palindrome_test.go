package leetcode

import "testing"

func TestBreakPalindromeExamples(t *testing.T) {
	if got := breakPalindrome("abccba"); got != "aaccba" {
		t.Fatalf("breakPalindrome() = %q, want aaccba", got)
	}
	if got := breakPalindrome("a"); got != "" {
		t.Fatalf("breakPalindrome() = %q, want empty", got)
	}
}

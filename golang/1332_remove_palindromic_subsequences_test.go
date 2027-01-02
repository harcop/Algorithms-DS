package leetcode

import "testing"

func TestRemovePalindromeSubExamples(t *testing.T) {
	if got := removePalindromeSub("ababa"); got != 1 {
		t.Fatalf("removePalindromeSub() = %d, want 1", got)
	}
	if got := removePalindromeSub("abb"); got != 2 {
		t.Fatalf("removePalindromeSub() = %d, want 2", got)
	}
	if got := removePalindromeSub("baabb"); got != 2 {
		t.Fatalf("removePalindromeSub() = %d, want 2", got)
	}
}

package leetcode

import "testing"

func TestPrimePalindromeExamples(t *testing.T) {
	if got := primePalindrome(6); got != 7 {
		t.Fatalf("primePalindrome() = %d, want 7", got)
	}
	if got := primePalindrome(8); got != 11 {
		t.Fatalf("primePalindrome() = %d, want 11", got)
	}
	if got := primePalindrome(13); got != 101 {
		t.Fatalf("primePalindrome() = %d, want 101", got)
	}
}

package leetcode

import "testing"

func TestIsValidPalindromeExamples(t *testing.T) {
	if !isValidPalindrome("abcdeca", 2) {
		t.Fatal("isValidPalindrome(abcdeca, 2) = false, want true")
	}
	if !isValidPalindrome("abbababa", 1) {
		t.Fatal("isValidPalindrome(abbababa, 1) = false, want true")
	}
	if isValidPalindrome("abc", 1) {
		t.Fatal("isValidPalindrome(abc, 1) = true, want false")
	}
}

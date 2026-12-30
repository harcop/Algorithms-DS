package leetcode

import "testing"

func TestMinMovesPalindromeExamples(t *testing.T) {
	if got := minMovesPalindrome([]int{1, 2}); got != 2 {
		t.Fatalf("minMovesPalindrome() = %d, want 2", got)
	}
	if got := minMovesPalindrome([]int{1, 3, 4, 1, 5}); got != 3 {
		t.Fatalf("minMovesPalindrome() = %d, want 3", got)
	}
}

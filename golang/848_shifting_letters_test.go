package leetcode

import "testing"

func TestShiftingLettersExample(t *testing.T) {
	if got := shiftingLetters("abc", []int{3, 5, 9}); got != "rpl" {
		t.Fatalf("shiftingLetters() = %q, want rpl", got)
	}
}

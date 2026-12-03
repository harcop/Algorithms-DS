package leetcode

import "testing"

func TestMakeLargestSpecialExamples(t *testing.T) {
	if got := makeLargestSpecial("11011000"); got != "11100100" {
		t.Fatalf("makeLargestSpecial() = %q, want 11100100", got)
	}
	if got := makeLargestSpecial("10"); got != "10" {
		t.Fatalf("makeLargestSpecial() = %q, want 10", got)
	}
}

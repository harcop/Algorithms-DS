package leetcode

import "testing"

func TestLastSubstringExamples(t *testing.T) {
	if got := lastSubstring("abab"); got != "bab" {
		t.Fatalf("lastSubstring() = %q, want %q", got, "bab")
	}
	if got := lastSubstring("leetcode"); got != "tcode" {
		t.Fatalf("lastSubstring() = %q, want %q", got, "tcode")
	}
}

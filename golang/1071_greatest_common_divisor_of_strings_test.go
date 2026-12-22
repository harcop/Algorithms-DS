package leetcode

import "testing"

func TestGcdOfStringsExamples(t *testing.T) {
	if got := gcdOfStrings("ABCABC", "ABC"); got != "ABC" {
		t.Fatalf("gcdOfStrings() = %q, want ABC", got)
	}
	if got := gcdOfStrings("ABABAB", "ABAB"); got != "AB" {
		t.Fatalf("gcdOfStrings() = %q, want AB", got)
	}
	if got := gcdOfStrings("LEET", "CODE"); got != "" {
		t.Fatalf("gcdOfStrings() = %q, want empty", got)
	}
}

package leetcode

import "testing"

func TestLongestRepeatingSubstringExamples(t *testing.T) {
	if got := longestRepeatingSubstring("abcd"); got != 0 {
		t.Fatalf("longestRepeatingSubstring() = %d, want 0", got)
	}
	if got := longestRepeatingSubstring("abbaba"); got != 2 {
		t.Fatalf("longestRepeatingSubstring() = %d, want 2", got)
	}
	if got := longestRepeatingSubstring("aabcaabdaab"); got != 3 {
		t.Fatalf("longestRepeatingSubstring() = %d, want 3", got)
	}
}

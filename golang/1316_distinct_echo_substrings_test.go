package leetcode

import "testing"

func TestDistinctEchoSubstringsExamples(t *testing.T) {
	if got := distinctEchoSubstrings("abcabcabc"); got != 3 {
		t.Fatalf("distinctEchoSubstrings() = %d, want 3", got)
	}
	if got := distinctEchoSubstrings("leetcodeleetcode"); got != 2 {
		t.Fatalf("distinctEchoSubstrings() = %d, want 2", got)
	}
}

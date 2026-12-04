package leetcode

import "testing"

func TestNumMatchingSubseqExample(t *testing.T) {
	got := numMatchingSubseq("abcde", []string{"a", "bb", "acd", "ace"})
	if got != 3 {
		t.Fatalf("numMatchingSubseq() = %d, want 3", got)
	}
}

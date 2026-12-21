package leetcode

import "testing"

func TestLongestStrChainExamples(t *testing.T) {
	if got := longestStrChain([]string{"a", "b", "ba", "bca", "bda", "bdca"}); got != 4 {
		t.Fatalf("longestStrChain() = %d, want 4", got)
	}
	if got := longestStrChain([]string{"xbc", "pcxbcf", "xb", "cxbc", "pcxbc"}); got != 5 {
		t.Fatalf("longestStrChain() = %d, want 5", got)
	}
	if got := longestStrChain([]string{"abcd", "dbqca"}); got != 1 {
		t.Fatalf("longestStrChain() = %d, want 1", got)
	}
}

package leetcode

import "testing"

func TestDistinctSubseqIIExamples(t *testing.T) {
	if got := distinctSubseqII("abc"); got != 7 {
		t.Fatalf("distinctSubseqII(abc) = %d, want 7", got)
	}
	if got := distinctSubseqII("aba"); got != 6 {
		t.Fatalf("distinctSubseqII(aba) = %d, want 6", got)
	}
	if got := distinctSubseqII("aaa"); got != 3 {
		t.Fatalf("distinctSubseqII(aaa) = %d, want 3", got)
	}
}

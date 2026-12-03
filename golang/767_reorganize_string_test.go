package leetcode

import "testing"

func TestReorganizeStringExamples(t *testing.T) {
	if got := reorganizeString("aab"); got != "aba" {
		t.Fatalf("reorganizeString() = %q, want aba", got)
	}
	if got := reorganizeString("vvvlo"); got != "vlvov" {
		t.Fatalf("reorganizeString() = %q, want vlvov", got)
	}
	if got := reorganizeString("aaab"); got != "" {
		t.Fatalf("reorganizeString() = %q, want empty", got)
	}
}

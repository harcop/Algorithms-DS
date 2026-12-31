package leetcode

import "testing"

func TestEncodeNumberExamples(t *testing.T) {
	if got := encodeNumber(23); got != "1000" {
		t.Fatalf("encodeNumber(23) = %q, want %q", got, "1000")
	}
	if got := encodeNumber(107); got != "101100" {
		t.Fatalf("encodeNumber(107) = %q, want %q", got, "101100")
	}
	if got := encodeNumber(0); got != "" {
		t.Fatalf("encodeNumber(0) = %q, want empty", got)
	}
}

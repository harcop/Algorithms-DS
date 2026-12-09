package leetcode

import "testing"

func TestDecodeAtIndexExamples(t *testing.T) {
	if got := decodeAtIndex("leet2code3", 10); got != "o" {
		t.Fatalf("decodeAtIndex() = %q, want o", got)
	}
	if got := decodeAtIndex("ha22", 5); got != "h" {
		t.Fatalf("decodeAtIndex() = %q, want h", got)
	}
	if got := decodeAtIndex("a2345678999999999999999", 1); got != "a" {
		t.Fatalf("decodeAtIndex() = %q, want a", got)
	}
}

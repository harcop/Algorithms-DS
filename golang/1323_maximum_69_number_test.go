package leetcode

import "testing"

func TestMaximum69NumberExamples(t *testing.T) {
	if got := maximum69Number(9669); got != 9969 {
		t.Fatalf("maximum69Number() = %d, want 9969", got)
	}
	if got := maximum69Number(9996); got != 9999 {
		t.Fatalf("maximum69Number() = %d, want 9999", got)
	}
	if got := maximum69Number(9999); got != 9999 {
		t.Fatalf("maximum69Number() = %d, want 9999", got)
	}
}

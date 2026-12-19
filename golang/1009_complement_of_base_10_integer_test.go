package leetcode

import "testing"

func TestBitwiseComplementExamples(t *testing.T) {
	if got := bitwiseComplement(5); got != 2 {
		t.Fatalf("bitwiseComplement() = %d, want 2", got)
	}
	if got := bitwiseComplement(7); got != 0 {
		t.Fatalf("bitwiseComplement() = %d, want 0", got)
	}
	if got := bitwiseComplement(10); got != 5 {
		t.Fatalf("bitwiseComplement() = %d, want 5", got)
	}
}

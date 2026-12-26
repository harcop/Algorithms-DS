package leetcode

import "testing"

func TestLongestDecompositionExamples(t *testing.T) {
	if got := longestDecomposition("ghiabcdefhelloadamhelloabcdefghi"); got != 7 {
		t.Fatalf("longestDecomposition() = %d, want 7", got)
	}
	if got := longestDecomposition("merchant"); got != 1 {
		t.Fatalf("longestDecomposition() = %d, want 1", got)
	}
	if got := longestDecomposition("antaprezatepzapreanta"); got != 11 {
		t.Fatalf("longestDecomposition() = %d, want 11", got)
	}
}

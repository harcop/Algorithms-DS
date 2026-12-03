package leetcode

import "testing"

func TestKthGrammarExamples(t *testing.T) {
	if got := kthGrammar(1, 1); got != 0 {
		t.Fatalf("kthGrammar(1, 1) = %d, want 0", got)
	}
	if got := kthGrammar(2, 2); got != 1 {
		t.Fatalf("kthGrammar(2, 2) = %d, want 1", got)
	}
	if got := kthGrammar(4, 5); got != 1 {
		t.Fatalf("kthGrammar(4, 5) = %d, want 1", got)
	}
}

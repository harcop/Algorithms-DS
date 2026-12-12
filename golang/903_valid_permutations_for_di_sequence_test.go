package leetcode

import "testing"

func TestNumPermsDISequenceExamples(t *testing.T) {
	if got := numPermsDISequence("DID"); got != 5 {
		t.Fatalf("numPermsDISequence(DID) = %d, want 5", got)
	}
	if got := numPermsDISequence("D"); got != 1 {
		t.Fatalf("numPermsDISequence(D) = %d, want 1", got)
	}
}

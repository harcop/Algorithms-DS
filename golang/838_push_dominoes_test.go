package leetcode

import "testing"

func TestPushDominoesExamples(t *testing.T) {
	if got := pushDominoes("RR.L"); got != "RR.L" {
		t.Fatalf("pushDominoes() = %q, want RR.L", got)
	}
	if got := pushDominoes(".L.R...LR..L.."); got != "LL.RR.LLRRLL.." {
		t.Fatalf("pushDominoes() = %q, want LL.RR.LLRRLL..", got)
	}
}

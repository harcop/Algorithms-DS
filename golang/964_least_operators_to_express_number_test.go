package leetcode

import "testing"

func TestLeastOpsExpressTargetExamples(t *testing.T) {
	if got := leastOpsExpressTarget(3, 19); got != 5 {
		t.Fatalf("leastOpsExpressTarget(3, 19) = %d, want 5", got)
	}
	if got := leastOpsExpressTarget(5, 501); got != 8 {
		t.Fatalf("leastOpsExpressTarget(5, 501) = %d, want 8", got)
	}
}

package leetcode

import "testing"

func TestNumRollsToTargetExamples(t *testing.T) {
	if got := numRollsToTarget(1, 6, 3); got != 1 {
		t.Fatalf("numRollsToTarget() = %d, want 1", got)
	}
	if got := numRollsToTarget(2, 6, 7); got != 6 {
		t.Fatalf("numRollsToTarget() = %d, want 6", got)
	}
	if got := numRollsToTarget(30, 30, 500); got != 222616187 {
		t.Fatalf("numRollsToTarget() = %d, want 222616187", got)
	}
}

package leetcode

import "testing"

func TestSubtractProductAndSumExamples(t *testing.T) {
	if got := subtractProductAndSum(234); got != 15 {
		t.Fatalf("subtractProductAndSum(234) = %d, want 15", got)
	}
	if got := subtractProductAndSum(4421); got != 21 {
		t.Fatalf("subtractProductAndSum(4421) = %d, want 21", got)
	}
}

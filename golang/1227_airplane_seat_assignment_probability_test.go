package leetcode

import "testing"

func TestNthPersonGetsNthSeatExamples(t *testing.T) {
	if got := nthPersonGetsNthSeat(1); got != 1 {
		t.Fatalf("nthPersonGetsNthSeat(1) = %v, want 1", got)
	}
	if got := nthPersonGetsNthSeat(2); got != 0.5 {
		t.Fatalf("nthPersonGetsNthSeat(2) = %v, want 0.5", got)
	}
}

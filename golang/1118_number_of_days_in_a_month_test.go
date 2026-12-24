package leetcode

import "testing"

func TestNumberOfDaysExamples(t *testing.T) {
	if got := numberOfDays(1992, 7); got != 31 {
		t.Fatalf("numberOfDays() = %d, want 31", got)
	}
	if got := numberOfDays(2000, 2); got != 29 {
		t.Fatalf("numberOfDays() = %d, want 29", got)
	}
	if got := numberOfDays(1900, 2); got != 28 {
		t.Fatalf("numberOfDays() = %d, want 28", got)
	}
}

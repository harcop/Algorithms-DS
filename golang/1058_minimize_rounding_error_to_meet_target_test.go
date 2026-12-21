package leetcode

import "testing"

func TestMinimizeErrorExamples(t *testing.T) {
	if got := minimizeError([]string{"0.700", "2.800", "4.900"}, 8); got != "1.000" {
		t.Fatalf("minimizeError() = %q, want 1.000", got)
	}
	if got := minimizeError([]string{"1.500", "2.500", "3.500"}, 10); got != "-1" {
		t.Fatalf("minimizeError() = %q, want -1", got)
	}
	if got := minimizeError([]string{"1.500", "2.500", "3.500"}, 9); got != "1.500" {
		t.Fatalf("minimizeError() = %q, want 1.500", got)
	}
}

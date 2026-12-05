package leetcode

import "testing"

func TestRacecarExamples(t *testing.T) {
	if got := racecar(3); got != 2 {
		t.Fatalf("racecar(3) = %d, want 2", got)
	}
	if got := racecar(6); got != 5 {
		t.Fatalf("racecar(6) = %d, want 5", got)
	}
}

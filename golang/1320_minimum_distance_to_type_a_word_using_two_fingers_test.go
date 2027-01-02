package leetcode

import "testing"

func TestMinimumDistanceExamples(t *testing.T) {
	if got := minimumDistance("CAKE"); got != 3 {
		t.Fatalf("minimumDistance() = %d, want 3", got)
	}
	if got := minimumDistance("HAPPY"); got != 6 {
		t.Fatalf("minimumDistance() = %d, want 6", got)
	}
}

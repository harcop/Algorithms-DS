package leetcode

import "testing"

func TestMinEatingSpeedExamples(t *testing.T) {
	if got := minEatingSpeed([]int{3, 6, 7, 11}, 8); got != 4 {
		t.Fatalf("minEatingSpeed() = %d, want 4", got)
	}
	if got := minEatingSpeed([]int{30, 11, 23, 4, 20}, 5); got != 30 {
		t.Fatalf("minEatingSpeed() = %d, want 30", got)
	}
	if got := minEatingSpeed([]int{30, 11, 23, 4, 20}, 6); got != 23 {
		t.Fatalf("minEatingSpeed() = %d, want 23", got)
	}
}

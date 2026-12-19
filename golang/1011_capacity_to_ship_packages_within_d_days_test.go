package leetcode

import "testing"

func TestShipWithinDaysExamples(t *testing.T) {
	if got := shipWithinDays([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 5); got != 15 {
		t.Fatalf("shipWithinDays() = %d, want 15", got)
	}
	if got := shipWithinDays([]int{3, 2, 2, 4, 1, 4}, 3); got != 6 {
		t.Fatalf("shipWithinDays() = %d, want 6", got)
	}
	if got := shipWithinDays([]int{1, 2, 3, 1, 1}, 4); got != 3 {
		t.Fatalf("shipWithinDays() = %d, want 3", got)
	}
}

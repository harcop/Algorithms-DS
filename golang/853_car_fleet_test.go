package leetcode

import "testing"

func TestCarFleetExamples(t *testing.T) {
	if got := carFleet(12, []int{10, 8, 0, 5, 3}, []int{2, 4, 1, 1, 3}); got != 3 {
		t.Fatalf("carFleet() = %d, want 3", got)
	}
	if got := carFleet(10, []int{3}, []int{3}); got != 1 {
		t.Fatalf("carFleet() = %d, want 1", got)
	}
	if got := carFleet(100, []int{0, 2, 4}, []int{4, 2, 1}); got != 1 {
		t.Fatalf("carFleet() = %d, want 1", got)
	}
}

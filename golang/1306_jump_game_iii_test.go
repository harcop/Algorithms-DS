package leetcode

import "testing"

func TestCanReachExamples(t *testing.T) {
	if !canReach([]int{4, 2, 3, 0, 3, 1, 2}, 5) {
		t.Fatal("canReach() = false, want true")
	}
	if !canReach([]int{4, 2, 3, 0, 3, 1, 2}, 0) {
		t.Fatal("canReach() = false, want true")
	}
	if canReach([]int{3, 0, 2, 1, 2}, 2) {
		t.Fatal("canReach() = true, want false")
	}
}

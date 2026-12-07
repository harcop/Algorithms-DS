package leetcode

import "testing"

func TestMaxProfitAssignmentExamples(t *testing.T) {
	got := maxProfitAssignment([]int{2, 4, 6, 8, 10}, []int{10, 20, 30, 40, 50}, []int{4, 5, 6, 7})
	if got != 100 {
		t.Fatalf("maxProfitAssignment() = %d, want 100", got)
	}
	got = maxProfitAssignment([]int{85, 47, 57}, []int{24, 66, 99}, []int{40, 25, 25})
	if got != 0 {
		t.Fatalf("maxProfitAssignment() = %d, want 0", got)
	}
}

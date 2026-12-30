package leetcode

import "testing"

func TestJobSchedulingExamples(t *testing.T) {
	if got := jobScheduling([]int{1, 2, 3, 3}, []int{3, 4, 5, 6}, []int{50, 10, 40, 70}); got != 120 {
		t.Fatalf("jobScheduling() = %d, want 120", got)
	}
	if got := jobScheduling([]int{1, 2, 3, 4, 6}, []int{3, 5, 10, 6, 9}, []int{20, 20, 100, 70, 60}); got != 150 {
		t.Fatalf("jobScheduling() = %d, want 150", got)
	}
	if got := jobScheduling([]int{1, 1, 1}, []int{2, 3, 4}, []int{5, 6, 4}); got != 6 {
		t.Fatalf("jobScheduling() = %d, want 6", got)
	}
}

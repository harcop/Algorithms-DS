package leetcode

import "testing"

func TestDietPlanPerformanceExamples(t *testing.T) {
	if got := dietPlanPerformance([]int{1, 2, 3, 4, 5}, 1, 3, 3); got != 0 {
		t.Fatalf("dietPlanPerformance() = %d, want 0", got)
	}
	if got := dietPlanPerformance([]int{3, 2}, 2, 0, 1); got != 1 {
		t.Fatalf("dietPlanPerformance() = %d, want 1", got)
	}
	if got := dietPlanPerformance([]int{6, 5, 0, 0}, 2, 1, 5); got != 0 {
		t.Fatalf("dietPlanPerformance() = %d, want 0", got)
	}
}

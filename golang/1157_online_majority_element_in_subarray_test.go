package leetcode

import "testing"

func TestMajorityCheckerExample(t *testing.T) {
	checker := NewMajorityChecker([]int{1, 1, 2, 2, 1, 1})
	if got := checker.Query(0, 5, 4); got != 1 {
		t.Fatalf("Query(0, 5, 4) = %d, want 1", got)
	}
	if got := checker.Query(0, 3, 3); got != -1 {
		t.Fatalf("Query(0, 3, 3) = %d, want -1", got)
	}
	if got := checker.Query(2, 3, 2); got != 2 {
		t.Fatalf("Query(2, 3, 2) = %d, want 2", got)
	}
}

package leetcode

import "testing"

func TestNumSubmatrixSumTargetExamples(t *testing.T) {
	if got := numSubmatrixSumTarget([][]int{{0, 1, 0}, {1, 1, 1}, {0, 1, 0}}, 0); got != 4 {
		t.Fatalf("numSubmatrixSumTarget() = %d, want 4", got)
	}
	if got := numSubmatrixSumTarget([][]int{{1, -1}, {-1, 1}}, 0); got != 5 {
		t.Fatalf("numSubmatrixSumTarget() = %d, want 5", got)
	}
	if got := numSubmatrixSumTarget([][]int{{904}}, 0); got != 0 {
		t.Fatalf("numSubmatrixSumTarget() = %d, want 0", got)
	}
}

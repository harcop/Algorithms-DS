package leetcode

import "testing"

func TestMaxEqualRowsAfterFlipsExamples(t *testing.T) {
	if got := maxEqualRowsAfterFlips([][]int{{0, 1}, {1, 1}}); got != 1 {
		t.Fatalf("maxEqualRowsAfterFlips() = %d, want 1", got)
	}
	if got := maxEqualRowsAfterFlips([][]int{{0, 1}, {1, 0}}); got != 2 {
		t.Fatalf("maxEqualRowsAfterFlips() = %d, want 2", got)
	}
	if got := maxEqualRowsAfterFlips([][]int{{0, 0, 0}, {0, 0, 1}, {1, 1, 0}}); got != 2 {
		t.Fatalf("maxEqualRowsAfterFlips() = %d, want 2", got)
	}
}

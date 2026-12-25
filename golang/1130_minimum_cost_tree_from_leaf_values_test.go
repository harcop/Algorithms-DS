package leetcode

import "testing"

func TestMctFromLeafValuesExamples(t *testing.T) {
	if got := mctFromLeafValues([]int{6, 2, 4}); got != 32 {
		t.Fatalf("mctFromLeafValues() = %d, want 32", got)
	}
	if got := mctFromLeafValues([]int{4, 11}); got != 44 {
		t.Fatalf("mctFromLeafValues() = %d, want 44", got)
	}
}

package leetcode

import "testing"

func TestGetDecimalValueExamples(t *testing.T) {
	if got := getDecimalValue(vecToList([]int{1, 0, 1})); got != 5 {
		t.Fatalf("getDecimalValue() = %d, want 5", got)
	}
	if got := getDecimalValue(vecToList([]int{0})); got != 0 {
		t.Fatalf("getDecimalValue() = %d, want 0", got)
	}
}

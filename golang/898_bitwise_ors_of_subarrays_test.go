package leetcode

import "testing"

func TestSubarrayBitwiseORsExamples(t *testing.T) {
	if got := subarrayBitwiseORs([]int{0}); got != 1 {
		t.Fatalf("subarrayBitwiseORs() = %d, want 1", got)
	}
	if got := subarrayBitwiseORs([]int{1, 1, 2}); got != 3 {
		t.Fatalf("subarrayBitwiseORs() = %d, want 3", got)
	}
	if got := subarrayBitwiseORs([]int{1, 2, 4}); got != 6 {
		t.Fatalf("subarrayBitwiseORs() = %d, want 6", got)
	}
}

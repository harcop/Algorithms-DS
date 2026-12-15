package leetcode

import "testing"

func TestMinIncrementForUniqueExamples(t *testing.T) {
	if got := minIncrementForUnique([]int{1, 2, 2}); got != 1 {
		t.Fatalf("minIncrementForUnique() = %d, want 1", got)
	}
	if got := minIncrementForUnique([]int{3, 2, 1, 2, 1, 7}); got != 6 {
		t.Fatalf("minIncrementForUnique() = %d, want 6", got)
	}
}

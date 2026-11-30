package leetcode

import "testing"

func TestDominantIndexExamples(t *testing.T) {
	if got := dominantIndex([]int{3, 6, 1, 0}); got != 1 {
		t.Fatalf("dominantIndex() = %d, want 1", got)
	}
	if got := dominantIndex([]int{1, 2, 3, 4}); got != -1 {
		t.Fatalf("dominantIndex() = %d, want -1", got)
	}
	if got := dominantIndex([]int{1}); got != 0 {
		t.Fatalf("dominantIndex() = %d, want 0", got)
	}
}

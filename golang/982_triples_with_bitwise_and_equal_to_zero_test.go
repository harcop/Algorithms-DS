package leetcode

import "testing"

func TestCountTripletsExamples(t *testing.T) {
	if got := countTriplets([]int{2, 1, 3}); got != 12 {
		t.Fatalf("countTriplets() = %d, want 12", got)
	}
	if got := countTriplets([]int{0, 0, 0}); got != 27 {
		t.Fatalf("countTriplets() = %d, want 27", got)
	}
}

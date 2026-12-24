package leetcode

import (
	"math"
	"testing"
)

func TestMaximumAverageSubtreeExamples(t *testing.T) {
	if got := maximumAverageSubtree(makeTree(5, makeTree(6, nil, nil), makeTree(1, nil, nil))); math.Abs(got-6) > 1e-5 {
		t.Fatalf("maximumAverageSubtree() = %f, want 6", got)
	}
	if got := maximumAverageSubtree(makeTree(0, nil, makeTree(1, nil, nil))); math.Abs(got-1) > 1e-5 {
		t.Fatalf("maximumAverageSubtree() = %f, want 1", got)
	}
}

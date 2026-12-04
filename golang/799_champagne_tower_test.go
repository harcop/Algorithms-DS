package leetcode

import (
	"math"
	"testing"
)

func TestChampagneTowerExamples(t *testing.T) {
	if got := champagneTower(1, 1, 1); math.Abs(got-0) > 1e-6 {
		t.Fatalf("champagneTower() = %v, want 0", got)
	}
	if got := champagneTower(2, 1, 1); math.Abs(got-0.5) > 1e-6 {
		t.Fatalf("champagneTower() = %v, want 0.5", got)
	}
	if got := champagneTower(100000009, 33, 17); math.Abs(got-1) > 1e-6 {
		t.Fatalf("champagneTower() = %v, want 1", got)
	}
}

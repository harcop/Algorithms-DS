package leetcode

import (
	"math"
	"testing"
)

func TestLargestTriangleAreaExample(t *testing.T) {
	points := [][]int{{0, 0}, {0, 1}, {1, 0}, {0, 2}, {2, 0}}
	if got := largestTriangleArea(points); math.Abs(got-2) > 1e-5 {
		t.Fatalf("largestTriangleArea() = %v, want 2", got)
	}
}

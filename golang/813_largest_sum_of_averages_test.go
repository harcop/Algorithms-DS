package leetcode

import (
	"math"
	"testing"
)

func TestLargestSumOfAveragesExample(t *testing.T) {
	got := largestSumOfAverages([]int{9, 1, 2, 3, 9}, 3)
	if math.Abs(got-20) > 1e-6 {
		t.Fatalf("largestSumOfAverages() = %v, want 20", got)
	}
}

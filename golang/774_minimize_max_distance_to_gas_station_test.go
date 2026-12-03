package leetcode

import (
	"math"
	"testing"
)

func TestMinmaxGasDistExamples(t *testing.T) {
	stations := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	if got := minmaxGasDist(stations, 9); math.Abs(got-0.5) > 1e-6 {
		t.Fatalf("minmaxGasDist() = %v, want 0.5", got)
	}
	stations = []int{23, 24, 36, 39, 46, 56, 57, 65, 84, 98}
	if got := minmaxGasDist(stations, 1); math.Abs(got-14) > 1e-6 {
		t.Fatalf("minmaxGasDist() = %v, want 14", got)
	}
}

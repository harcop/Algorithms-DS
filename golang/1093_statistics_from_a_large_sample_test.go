package leetcode

import (
	"math"
	"testing"
)

func TestSampleStatsExamples(t *testing.T) {
	count := make([]int, 256)
	count[1], count[2], count[3] = 1, 3, 4
	if got := sampleStats(count); !sameStats(got, []float64{1, 3, 2.375, 2.5, 3}) {
		t.Fatalf("sampleStats() = %v, want [1 3 2.375 2.5 3]", got)
	}
	count = make([]int, 256)
	count[1], count[2], count[3], count[4] = 4, 3, 2, 2
	if got := sampleStats(count); !sameStats(got, []float64{1, 4, 24.0 / 11.0, 2, 1}) {
		t.Fatalf("sampleStats() = %v, want [1 4 2.18182 2 1]", got)
	}
}

func sameStats(got, want []float64) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-5 {
			return false
		}
	}
	return true
}

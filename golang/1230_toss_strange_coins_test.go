package leetcode

import (
	"math"
	"testing"
)

func TestProbabilityOfHeadsExamples(t *testing.T) {
	if got := probabilityOfHeads([]float64{0.4}, 1); math.Abs(got-0.4) > 1e-5 {
		t.Fatalf("probabilityOfHeads() = %v, want 0.4", got)
	}
	if got := probabilityOfHeads([]float64{0.5, 0.5, 0.5, 0.5, 0.5}, 0); math.Abs(got-0.03125) > 1e-5 {
		t.Fatalf("probabilityOfHeads() = %v, want 0.03125", got)
	}
}

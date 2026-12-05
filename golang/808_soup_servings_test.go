package leetcode

import (
	"math"
	"testing"
)

func TestSoupServingsExamples(t *testing.T) {
	if got := soupServings(50); math.Abs(got-0.625) > 1e-6 {
		t.Fatalf("soupServings(50) = %v, want 0.625", got)
	}
	if got := soupServings(100); math.Abs(got-0.71875) > 1e-6 {
		t.Fatalf("soupServings(100) = %v, want 0.71875", got)
	}
}

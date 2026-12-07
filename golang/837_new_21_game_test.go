package leetcode

import (
	"math"
	"testing"
)

func TestNew21GameExamples(t *testing.T) {
	if got := new21Game(10, 1, 10); math.Abs(got-1) > 1e-5 {
		t.Fatalf("new21Game() = %v, want 1", got)
	}
	if got := new21Game(6, 1, 10); math.Abs(got-0.6) > 1e-5 {
		t.Fatalf("new21Game() = %v, want 0.6", got)
	}
	if got := new21Game(21, 17, 10); math.Abs(got-0.73278) > 1e-5 {
		t.Fatalf("new21Game() = %v, want 0.73278", got)
	}
}

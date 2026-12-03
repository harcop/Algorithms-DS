package leetcode

import "testing"

func TestCanTransformExamples(t *testing.T) {
	if !canTransform("RXXLRXRXL", "XRLXXRRLX") {
		t.Fatalf("canTransform() = false, want true")
	}
	if canTransform("X", "L") {
		t.Fatalf("canTransform() = true, want false")
	}
}

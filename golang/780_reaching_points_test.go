package leetcode

import "testing"

func TestReachingPointsExamples(t *testing.T) {
	if !reachingPoints(1, 1, 3, 5) {
		t.Fatalf("reachingPoints(1, 1, 3, 5) = false, want true")
	}
	if reachingPoints(1, 1, 2, 2) {
		t.Fatalf("reachingPoints(1, 1, 2, 2) = true, want false")
	}
	if !reachingPoints(1, 1, 1, 1) {
		t.Fatalf("reachingPoints(1, 1, 1, 1) = false, want true")
	}
}

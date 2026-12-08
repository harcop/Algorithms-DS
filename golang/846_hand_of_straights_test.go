package leetcode

import "testing"

func TestIsNStraightHandExamples(t *testing.T) {
	if !isNStraightHand([]int{1, 2, 3, 6, 2, 3, 4, 7, 8}, 3) {
		t.Fatalf("isNStraightHand() = false, want true")
	}
	if isNStraightHand([]int{1, 2, 3, 4, 5}, 4) {
		t.Fatalf("isNStraightHand() = true, want false")
	}
}

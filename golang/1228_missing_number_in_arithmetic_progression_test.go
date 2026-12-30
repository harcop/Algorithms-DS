package leetcode

import "testing"

func TestMissingNumberInAPExamples(t *testing.T) {
	if got := missingNumberInAP([]int{5, 7, 11, 13}); got != 9 {
		t.Fatalf("missingNumberInAP() = %d, want 9", got)
	}
	if got := missingNumberInAP([]int{15, 13, 12}); got != 14 {
		t.Fatalf("missingNumberInAP() = %d, want 14", got)
	}
}

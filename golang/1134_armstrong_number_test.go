package leetcode

import "testing"

func TestIsArmstrongExamples(t *testing.T) {
	if !isArmstrong(153) {
		t.Fatal("isArmstrong() = false, want true")
	}
	if isArmstrong(123) {
		t.Fatal("isArmstrong() = true, want false")
	}
}

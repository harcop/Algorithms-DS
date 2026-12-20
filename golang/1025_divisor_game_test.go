package leetcode

import "testing"

func TestDivisorGameExamples(t *testing.T) {
	if !divisorGame(2) {
		t.Fatal("divisorGame(2) = false, want true")
	}
	if divisorGame(3) {
		t.Fatal("divisorGame(3) = true, want false")
	}
}

package leetcode

import "testing"

func TestXorGameExamples(t *testing.T) {
	if xorGame([]int{1, 1, 2}) {
		t.Fatalf("xorGame() = true, want false")
	}
	if !xorGame([]int{0, 1}) {
		t.Fatalf("xorGame() = false, want true")
	}
	if !xorGame([]int{1, 2, 3}) {
		t.Fatalf("xorGame() = false, want true")
	}
}

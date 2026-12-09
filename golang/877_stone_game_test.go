package leetcode

import "testing"

func TestStoneGameExample(t *testing.T) {
	if !stoneGame([]int{5, 3, 4, 5}) {
		t.Fatalf("stoneGame() = false, want true")
	}
	if !stoneGame([]int{3, 7, 2, 3}) {
		t.Fatalf("stoneGame() = false, want true")
	}
}

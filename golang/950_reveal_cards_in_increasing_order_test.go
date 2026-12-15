package leetcode

import "testing"

func TestDeckRevealedIncreasingExample(t *testing.T) {
	got := deckRevealedIncreasing([]int{17, 13, 11, 2, 3, 5, 7})
	want := []int{2, 13, 3, 11, 5, 17, 7}
	if !sameInts(got, want) {
		t.Fatalf("deckRevealedIncreasing() = %v, want %v", got, want)
	}
}

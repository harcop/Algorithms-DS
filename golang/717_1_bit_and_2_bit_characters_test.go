package leetcode

import "testing"

func TestIsOneBitCharacterExamples(t *testing.T) {
	if !isOneBitCharacter([]int{1, 0, 0}) {
		t.Fatal("isOneBitCharacter([1 0 0]) = false, want true")
	}
	if isOneBitCharacter([]int{1, 1, 1, 0}) {
		t.Fatal("isOneBitCharacter([1 1 1 0]) = true, want false")
	}
}

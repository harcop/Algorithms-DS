package leetcode

import "testing"

func TestIsPossibleDivideExamples(t *testing.T) {
	if !isPossibleDivide([]int{1, 2, 3, 3, 4, 4, 5, 6}, 4) {
		t.Fatal("isPossibleDivide() = false, want true")
	}
	if !isPossibleDivide([]int{3, 2, 1, 2, 3, 4, 3, 4, 5, 9, 10, 11}, 3) {
		t.Fatal("isPossibleDivide() = false, want true")
	}
	if isPossibleDivide([]int{1, 2, 3, 4}, 3) {
		t.Fatal("isPossibleDivide() = true, want false")
	}
}

package leetcode

import "testing"

func TestCanDivideIntoSubsequencesExamples(t *testing.T) {
	if !canDivideIntoSubsequences([]int{1, 2, 2, 3, 3, 4, 4}, 3) {
		t.Fatal("canDivideIntoSubsequences() = false, want true")
	}
	if canDivideIntoSubsequences([]int{5, 6, 6, 7, 8}, 3) {
		t.Fatal("canDivideIntoSubsequences() = true, want false")
	}
}

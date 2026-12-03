package leetcode

import "testing"

func TestIsIdealPermutationExamples(t *testing.T) {
	if !isIdealPermutation([]int{1, 0, 2}) {
		t.Fatalf("isIdealPermutation() = false, want true")
	}
	if isIdealPermutation([]int{1, 2, 0}) {
		t.Fatalf("isIdealPermutation() = true, want false")
	}
}

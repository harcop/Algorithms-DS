package leetcode

import "testing"

func TestValidateStackSequencesExamples(t *testing.T) {
	if !validateStackSequences([]int{1, 2, 3, 4, 5}, []int{4, 5, 3, 2, 1}) {
		t.Fatal("validateStackSequences() = false, want true")
	}
	if validateStackSequences([]int{1, 2, 3, 4, 5}, []int{4, 3, 5, 1, 2}) {
		t.Fatal("validateStackSequences() = true, want false")
	}
}

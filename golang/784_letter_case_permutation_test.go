package leetcode

import "testing"

func TestLetterCasePermutationExamples(t *testing.T) {
	got := letterCasePermutation("a1b2")
	want := []string{"a1b2", "a1B2", "A1b2", "A1B2"}
	if !sameStrings(got, want) {
		t.Fatalf("letterCasePermutation() = %v, want %v", got, want)
	}
	got = letterCasePermutation("3z4")
	want = []string{"3z4", "3Z4"}
	if !sameStrings(got, want) {
		t.Fatalf("letterCasePermutation() = %v, want %v", got, want)
	}
}

package leetcode

import "testing"

func TestNumSmallerByFrequencyExamples(t *testing.T) {
	got := numSmallerByFrequency([]string{"cbd"}, []string{"zaaaz"})
	if !sameInts(got, []int{1}) {
		t.Fatalf("numSmallerByFrequency() = %v, want [1]", got)
	}
	got = numSmallerByFrequency([]string{"bbb", "cc"}, []string{"a", "aa", "aaa", "aaaa"})
	if !sameInts(got, []int{1, 2}) {
		t.Fatalf("numSmallerByFrequency() = %v, want [1 2]", got)
	}
}

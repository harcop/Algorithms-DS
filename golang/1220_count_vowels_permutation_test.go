package leetcode

import "testing"

func TestCountVowelPermutationExamples(t *testing.T) {
	for n, want := range map[int]int{1: 5, 2: 10, 5: 68, 144: 18208803} {
		if got := countVowelPermutation(n); got != want {
			t.Fatalf("countVowelPermutation(%d) = %d, want %d", n, got, want)
		}
	}
}

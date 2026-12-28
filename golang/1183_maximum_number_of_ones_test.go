package leetcode

import "testing"

func TestMaximumNumberOfOnesExamples(t *testing.T) {
	if got := maximumNumberOfOnes(3, 3, 2, 1); got != 4 {
		t.Fatalf("maximumNumberOfOnes() = %d, want 4", got)
	}
	if got := maximumNumberOfOnes(3, 3, 2, 2); got != 6 {
		t.Fatalf("maximumNumberOfOnes() = %d, want 6", got)
	}
}

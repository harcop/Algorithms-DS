package leetcode

import "testing"

func TestLongestOnesExamples(t *testing.T) {
	if got := longestOnes([]int{1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 0}, 2); got != 6 {
		t.Fatalf("longestOnes() = %d, want 6", got)
	}
	if got := longestOnes([]int{0, 0, 1, 1, 0, 0, 1, 1, 1, 0, 1, 1, 0, 0, 0, 1, 1, 1, 1}, 3); got != 10 {
		t.Fatalf("longestOnes() = %d, want 10", got)
	}
}

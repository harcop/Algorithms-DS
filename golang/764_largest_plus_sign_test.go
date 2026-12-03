package leetcode

import "testing"

func TestOrderOfLargestPlusSignExamples(t *testing.T) {
	if got := orderOfLargestPlusSign(5, [][]int{{4, 2}}); got != 2 {
		t.Fatalf("orderOfLargestPlusSign() = %d, want 2", got)
	}
	if got := orderOfLargestPlusSign(1, [][]int{{0, 0}}); got != 0 {
		t.Fatalf("orderOfLargestPlusSign() = %d, want 0", got)
	}
}

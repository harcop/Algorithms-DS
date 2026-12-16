package leetcode

import "testing"

func TestSubarraysDivByKExamples(t *testing.T) {
	if got := subarraysDivByK([]int{4, 5, 0, -2, -3, 1}, 5); got != 7 {
		t.Fatalf("subarraysDivByK() = %d, want 7", got)
	}
	if got := subarraysDivByK([]int{5}, 9); got != 0 {
		t.Fatalf("subarraysDivByK() = %d, want 0", got)
	}
}

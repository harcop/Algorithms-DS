package leetcode

import "testing"

func TestFairCandySwapExamples(t *testing.T) {
	got := fairCandySwap([]int{1, 1}, []int{2, 2})
	if !sameInts(got, []int{1, 2}) {
		t.Fatalf("fairCandySwap() = %v, want [1 2]", got)
	}
	got = fairCandySwap([]int{1, 2}, []int{2, 3})
	if !sameInts(got, []int{1, 2}) {
		t.Fatalf("fairCandySwap() = %v, want [1 2]", got)
	}
	got = fairCandySwap([]int{2}, []int{1, 3})
	if !sameInts(got, []int{2, 3}) {
		t.Fatalf("fairCandySwap() = %v, want [2 3]", got)
	}
}

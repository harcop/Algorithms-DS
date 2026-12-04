package leetcode

import "testing"

func TestKthSmallestPrimeFractionExample(t *testing.T) {
	got := kthSmallestPrimeFraction([]int{1, 2, 3, 5}, 3)
	want := []int{2, 5}
	if !sameInts(got, want) {
		t.Fatalf("kthSmallestPrimeFraction() = %v, want %v", got, want)
	}
}

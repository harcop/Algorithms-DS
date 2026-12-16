package leetcode

import "testing"

func TestSortedSquaresExamples(t *testing.T) {
	got := sortedSquares([]int{-4, -1, 0, 3, 10})
	if !sameInts(got, []int{0, 1, 9, 16, 100}) {
		t.Fatalf("sortedSquares() = %v, want [0 1 9 16 100]", got)
	}
	got = sortedSquares([]int{-7, -3, 2, 3, 11})
	if !sameInts(got, []int{4, 9, 9, 49, 121}) {
		t.Fatalf("sortedSquares() = %v, want [4 9 9 49 121]", got)
	}
}

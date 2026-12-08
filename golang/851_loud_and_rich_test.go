package leetcode

import "testing"

func TestLoudAndRichExample(t *testing.T) {
	richer := [][]int{{1, 0}, {2, 1}, {3, 1}, {3, 7}, {4, 3}, {5, 3}, {6, 3}}
	quiet := []int{3, 2, 5, 4, 6, 1, 7, 0}
	got := loudAndRich(richer, quiet)
	want := []int{5, 5, 2, 5, 4, 5, 6, 7}
	if !sameInts(got, want) {
		t.Fatalf("loudAndRich() = %v, want %v", got, want)
	}
}

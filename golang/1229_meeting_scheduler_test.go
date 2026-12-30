package leetcode

import "testing"

func TestMinAvailableDurationExamples(t *testing.T) {
	got := minAvailableDuration([][]int{{10, 50}, {60, 120}, {140, 210}}, [][]int{{0, 15}, {60, 70}}, 8)
	if !sameInts(got, []int{60, 68}) {
		t.Fatalf("minAvailableDuration() = %v, want [60 68]", got)
	}
	got = minAvailableDuration([][]int{{10, 50}, {60, 120}, {140, 210}}, [][]int{{0, 15}, {60, 70}}, 12)
	if len(got) != 0 {
		t.Fatalf("minAvailableDuration() = %v, want none", got)
	}
}

package leetcode

import "testing"

func TestIntervalIntersectionExamples(t *testing.T) {
	first := [][]int{{0, 2}, {5, 10}, {13, 23}, {24, 25}}
	second := [][]int{{1, 5}, {8, 12}, {15, 24}, {25, 26}}
	got := intervalIntersection(first, second)
	want := [][]int{{1, 2}, {5, 5}, {8, 10}, {15, 23}, {24, 24}, {25, 25}}
	if !sameRows(got, want) {
		t.Fatalf("intervalIntersection() = %v, want %v", got, want)
	}
	if got = intervalIntersection([][]int{{1, 3}, {5, 9}}, nil); len(got) != 0 {
		t.Fatalf("intervalIntersection() = %v, want none", got)
	}
}

func sameRows(got, want [][]int) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if !sameInts(got[i], want[i]) {
			return false
		}
	}
	return true
}

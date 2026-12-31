package leetcode

import "testing"

func TestRemoveIntervalExamples(t *testing.T) {
	got := removeInterval([][]int{{0, 2}, {3, 4}, {5, 7}}, []int{1, 6})
	if !sameRows(got, [][]int{{0, 1}, {6, 7}}) {
		t.Fatalf("removeInterval() = %v", got)
	}
	got = removeInterval([][]int{{0, 5}}, []int{2, 3})
	if !sameRows(got, [][]int{{0, 2}, {3, 5}}) {
		t.Fatalf("removeInterval() = %v", got)
	}
	got = removeInterval([][]int{{-5, -4}, {-3, -2}, {1, 2}, {3, 5}, {8, 9}}, []int{-1, 4})
	if !sameRows(got, [][]int{{-5, -4}, {-3, -2}, {4, 5}, {8, 9}}) {
		t.Fatalf("removeInterval() = %v", got)
	}
}

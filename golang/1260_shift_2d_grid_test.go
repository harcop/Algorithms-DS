package leetcode

import "testing"

func TestShiftGridExamples(t *testing.T) {
	got := shiftGrid([][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}, 1)
	if !sameMatrix(got, [][]int{{9, 1, 2}, {3, 4, 5}, {6, 7, 8}}) {
		t.Fatalf("shiftGrid() = %v", got)
	}
	got = shiftGrid([][]int{{3, 8, 1, 9}, {19, 7, 2, 5}, {4, 6, 11, 10}, {12, 0, 21, 13}}, 4)
	if !sameMatrix(got, [][]int{{12, 0, 21, 13}, {3, 8, 1, 9}, {19, 7, 2, 5}, {4, 6, 11, 10}}) {
		t.Fatalf("shiftGrid() = %v", got)
	}
	got = shiftGrid([][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}, 9)
	if !sameMatrix(got, [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}) {
		t.Fatalf("shiftGrid() = %v", got)
	}
}

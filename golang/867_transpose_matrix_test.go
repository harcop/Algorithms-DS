package leetcode

import "testing"

func TestTransposeExamples(t *testing.T) {
	got := transpose([][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}})
	want := [][]int{{1, 4, 7}, {2, 5, 8}, {3, 6, 9}}
	if !sameMatrix(got, want) {
		t.Fatalf("transpose() = %v, want %v", got, want)
	}
	got = transpose([][]int{{1, 2, 3}, {4, 5, 6}})
	want = [][]int{{1, 4}, {2, 5}, {3, 6}}
	if !sameMatrix(got, want) {
		t.Fatalf("transpose() = %v, want %v", got, want)
	}
}

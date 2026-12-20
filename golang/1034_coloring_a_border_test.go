package leetcode

import "testing"

func TestColorBorderExamples(t *testing.T) {
	got := colorBorder([][]int{{1, 1}, {1, 2}}, 0, 0, 3)
	if !sameIntGrid(got, [][]int{{3, 3}, {3, 2}}) {
		t.Fatalf("colorBorder() = %v, want [[3 3] [3 2]]", got)
	}
	got = colorBorder([][]int{{1, 2, 2}, {2, 3, 2}}, 0, 1, 3)
	if !sameIntGrid(got, [][]int{{1, 3, 3}, {2, 3, 3}}) {
		t.Fatalf("colorBorder() = %v, want [[1 3 3] [2 3 3]]", got)
	}
	got = colorBorder([][]int{{1, 1, 1}, {1, 1, 1}, {1, 1, 1}}, 1, 1, 2)
	if !sameIntGrid(got, [][]int{{2, 2, 2}, {2, 1, 2}, {2, 2, 2}}) {
		t.Fatalf("colorBorder() = %v, want the border recolored", got)
	}
}

func sameIntGrid(got, want [][]int) bool {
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

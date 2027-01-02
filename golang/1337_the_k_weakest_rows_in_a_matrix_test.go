package leetcode

import "testing"

func TestKWeakestRowsExamples(t *testing.T) {
	mat := [][]int{{1, 1, 0, 0, 0}, {1, 1, 1, 1, 0}, {1, 0, 0, 0, 0}, {1, 1, 0, 0, 0}, {1, 1, 1, 1, 1}}
	if got := kWeakestRows(mat, 3); !sameInts(got, []int{2, 0, 3}) {
		t.Fatalf("kWeakestRows() = %v, want [2 0 3]", got)
	}
	mat = [][]int{{1, 0, 0, 0}, {1, 1, 1, 1}, {1, 0, 0, 0}, {1, 0, 0, 0}}
	if got := kWeakestRows(mat, 2); !sameInts(got, []int{0, 2}) {
		t.Fatalf("kWeakestRows() = %v, want [0 2]", got)
	}
}

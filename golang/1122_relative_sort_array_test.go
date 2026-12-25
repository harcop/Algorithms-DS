package leetcode

import "testing"

func TestRelativeSortArrayExamples(t *testing.T) {
	if got := relativeSortArray([]int{2, 3, 1, 3, 2, 4, 6, 7, 9, 2, 19}, []int{2, 1, 4, 3, 9, 6}); !sameInts(got, []int{2, 2, 2, 1, 4, 3, 3, 9, 6, 7, 19}) {
		t.Fatalf("relativeSortArray() = %v, want [2 2 2 1 4 3 3 9 6 7 19]", got)
	}
	if got := relativeSortArray([]int{28, 6, 22, 8, 44, 17}, []int{22, 28, 8, 6}); !sameInts(got, []int{22, 28, 8, 6, 17, 44}) {
		t.Fatalf("relativeSortArray() = %v, want [22 28 8 6 17 44]", got)
	}
}

package leetcode

import "testing"

func TestSortArrayExamples(t *testing.T) {
	if got := sortArray([]int{5, 2, 3, 1}); !sameInts(got, []int{1, 2, 3, 5}) {
		t.Fatalf("sortArray() = %v, want [1 2 3 5]", got)
	}
	if got := sortArray([]int{5, 1, 1, 2, 0, 0}); !sameInts(got, []int{0, 0, 1, 1, 2, 5}) {
		t.Fatalf("sortArray() = %v, want [0 0 1 1 2 5]", got)
	}
}

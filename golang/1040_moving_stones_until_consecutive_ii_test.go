package leetcode

import "testing"

func TestNumMovesStonesIIExamples(t *testing.T) {
	if got := numMovesStonesII([]int{7, 4, 9}); !sameInts(got, []int{1, 2}) {
		t.Fatalf("numMovesStonesII() = %v, want [1 2]", got)
	}
	if got := numMovesStonesII([]int{6, 5, 4, 3, 10}); !sameInts(got, []int{2, 3}) {
		t.Fatalf("numMovesStonesII() = %v, want [2 3]", got)
	}
}

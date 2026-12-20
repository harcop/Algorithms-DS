package leetcode

import "testing"

func TestNumMovesStonesExamples(t *testing.T) {
	if got := numMovesStones(1, 2, 5); !sameInts(got, []int{1, 2}) {
		t.Fatalf("numMovesStones() = %v, want [1 2]", got)
	}
	if got := numMovesStones(4, 3, 2); !sameInts(got, []int{0, 0}) {
		t.Fatalf("numMovesStones() = %v, want [0 0]", got)
	}
	if got := numMovesStones(3, 5, 1); !sameInts(got, []int{1, 2}) {
		t.Fatalf("numMovesStones() = %v, want [1 2]", got)
	}
}

package leetcode

import "testing"

func TestQueensAttacktheKingExamples(t *testing.T) {
	got := queensAttacktheKing([][]int{{0, 1}, {1, 0}, {4, 0}, {0, 4}, {3, 3}, {2, 4}}, []int{0, 0})
	if !samePoints(got, [][]int{{0, 1}, {1, 0}, {3, 3}}) {
		t.Fatalf("queensAttacktheKing() = %v", got)
	}
	got = queensAttacktheKing([][]int{{0, 0}, {1, 1}, {2, 2}, {3, 4}, {3, 5}, {4, 4}, {4, 5}}, []int{3, 3})
	if !samePoints(got, [][]int{{2, 2}, {3, 4}, {4, 4}}) {
		t.Fatalf("queensAttacktheKing() = %v", got)
	}
}

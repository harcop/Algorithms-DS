package leetcode

import "testing"

func TestAssignBikesIIExamples(t *testing.T) {
	if got := assignBikesII([][]int{{0, 0}, {2, 1}}, [][]int{{1, 2}, {3, 3}}); got != 6 {
		t.Fatalf("assignBikesII() = %d, want 6", got)
	}
	if got := assignBikesII([][]int{{0, 0}, {1, 1}, {2, 0}}, [][]int{{1, 0}, {2, 2}, {2, 1}}); got != 4 {
		t.Fatalf("assignBikesII() = %d, want 4", got)
	}
	if got := assignBikesII([][]int{{0, 0}, {1, 0}, {2, 0}, {3, 0}, {4, 0}}, [][]int{{0, 999}, {1, 999}, {2, 999}, {3, 999}, {4, 999}}); got != 4995 {
		t.Fatalf("assignBikesII() = %d, want 4995", got)
	}
}

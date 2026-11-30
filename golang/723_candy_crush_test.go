package leetcode

import "testing"

func TestCandyCrushExample(t *testing.T) {
	board := [][]int{
		{1, 3, 3, 3},
		{2, 2, 2, 4},
	}
	got := candyCrush(board)
	want := [][]int{
		{0, 0, 0, 0},
		{1, 0, 0, 4},
	}
	if !sameMatrix(got, want) {
		t.Fatalf("candyCrush() = %v, want %v", got, want)
	}
}

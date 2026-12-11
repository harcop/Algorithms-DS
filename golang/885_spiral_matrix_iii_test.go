package leetcode

import "testing"

func TestSpiralMatrixIIIExamples(t *testing.T) {
	got := spiralMatrixIII(1, 4, 0, 0)
	want := [][]int{{0, 0}, {0, 1}, {0, 2}, {0, 3}}
	if !sameMatrix(got, want) {
		t.Fatalf("spiralMatrixIII() = %v, want %v", got, want)
	}
	got = spiralMatrixIII(5, 6, 1, 4)
	want = [][]int{
		{1, 4}, {1, 5}, {2, 5}, {2, 4}, {2, 3}, {1, 3}, {0, 3}, {0, 4}, {0, 5},
		{3, 5}, {3, 4}, {3, 3}, {3, 2}, {2, 2}, {1, 2}, {0, 2},
		{4, 5}, {4, 4}, {4, 3}, {4, 2}, {4, 1}, {3, 1}, {2, 1}, {1, 1}, {0, 1},
		{4, 0}, {3, 0}, {2, 0}, {1, 0}, {0, 0},
	}
	if !sameMatrix(got, want) {
		t.Fatalf("spiralMatrixIII() = %v, want %v", got, want)
	}
}

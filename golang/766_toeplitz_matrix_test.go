package leetcode

import "testing"

func TestIsToeplitzMatrixExamples(t *testing.T) {
	matrix := [][]int{{1, 2, 3, 4}, {5, 1, 2, 3}, {9, 5, 1, 2}}
	if !isToeplitzMatrix(matrix) {
		t.Fatalf("isToeplitzMatrix() = false, want true")
	}
	matrix = [][]int{{1, 2}, {2, 2}}
	if isToeplitzMatrix(matrix) {
		t.Fatalf("isToeplitzMatrix() = true, want false")
	}
}

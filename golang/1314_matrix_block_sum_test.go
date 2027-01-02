package leetcode

import "testing"

func TestMatrixBlockSumExamples(t *testing.T) {
	mat := [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	if got := matrixBlockSum(mat, 1); !sameMatrix(got, [][]int{{12, 21, 16}, {27, 45, 33}, {24, 39, 28}}) {
		t.Fatalf("matrixBlockSum() = %v", got)
	}
	if got := matrixBlockSum(mat, 2); !sameMatrix(got, [][]int{{45, 45, 45}, {45, 45, 45}, {45, 45, 45}}) {
		t.Fatalf("matrixBlockSum() = %v", got)
	}
}

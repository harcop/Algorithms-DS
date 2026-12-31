package leetcode

import "testing"

func validReconstructedMatrix(got [][]int, upper, lower int, colsum []int) bool {
	if len(got) == 0 {
		return false
	}
	if len(got) != 2 || len(got[0]) != len(colsum) || len(got[1]) != len(colsum) {
		return false
	}
	sumUpper, sumLower := 0, 0
	for i, sum := range colsum {
		if got[0][i] < 0 || got[0][i] > 1 || got[1][i] < 0 || got[1][i] > 1 {
			return false
		}
		if got[0][i]+got[1][i] != sum {
			return false
		}
		sumUpper += got[0][i]
		sumLower += got[1][i]
	}
	return sumUpper == upper && sumLower == lower
}

func TestReconstructMatrixExamples(t *testing.T) {
	got := reconstructMatrix(2, 1, []int{1, 1, 1})
	if !validReconstructedMatrix(got, 2, 1, []int{1, 1, 1}) {
		t.Fatalf("reconstructMatrix() = %v", got)
	}
	if got := reconstructMatrix(2, 3, []int{2, 2, 1, 1}); len(got) != 0 {
		t.Fatalf("reconstructMatrix() = %v, want none", got)
	}
	got = reconstructMatrix(5, 5, []int{2, 1, 2, 0, 1, 0, 1, 2, 0, 1})
	if !validReconstructedMatrix(got, 5, 5, []int{2, 1, 2, 0, 1, 0, 1, 2, 0, 1}) {
		t.Fatalf("reconstructMatrix() = %v", got)
	}
}

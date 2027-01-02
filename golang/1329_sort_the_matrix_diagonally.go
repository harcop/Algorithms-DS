package leetcode

import "sort"

// LeetCode #1329 - Sort the Matrix Diagonally
//
// Cells that share the same row-minus-column key lie on one diagonal, and each diagonal is sorted in place.
func diagonalSort(mat [][]int) [][]int {
	rows, cols := len(mat), len(mat[0])
	diagonals := map[int][]int{}
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			diagonals[row-col] = append(diagonals[row-col], mat[row][col])
		}
	}
	for key, values := range diagonals {
		sort.Ints(values)
		diagonals[key] = values
	}
	index := map[int]int{}
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			key := row - col
			mat[row][col] = diagonals[key][index[key]]
			index[key]++
		}
	}
	return mat
}

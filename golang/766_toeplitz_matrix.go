package leetcode

// LeetCode #766 - Toeplitz Matrix
//
// Every value matches the one above and to its left, so each diagonal stays constant.
func isToeplitzMatrix(matrix [][]int) bool {
	for r := 1; r < len(matrix); r++ {
		for c := 1; c < len(matrix[0]); c++ {
			if matrix[r][c] != matrix[r-1][c-1] {
				return false
			}
		}
	}
	return true
}

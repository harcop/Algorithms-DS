package leetcode

// LeetCode #1277 - Count Square Submatrices with All Ones
//
// Each cell stores the largest square that ends there, and those sizes add up to every all-ones square.
func countSquares(matrix [][]int) int {
	rows, cols := len(matrix), len(matrix[0])
	answer := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if matrix[r][c] == 0 {
				continue
			}
			if r > 0 && c > 0 {
				matrix[r][c] = min(matrix[r-1][c], matrix[r][c-1], matrix[r-1][c-1]) + 1
			}
			answer += matrix[r][c]
		}
	}
	return answer
}

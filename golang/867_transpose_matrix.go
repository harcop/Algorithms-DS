package leetcode

// LeetCode #867 - Transpose Matrix
//
// Each value moves from row r, column c to row c, column r.
func transpose(matrix [][]int) [][]int {
	rows, cols := len(matrix), len(matrix[0])
	out := make([][]int, cols)
	for col := 0; col < cols; col++ {
		out[col] = make([]int, rows)
		for row := 0; row < rows; row++ {
			out[col][row] = matrix[row][col]
		}
	}
	return out
}

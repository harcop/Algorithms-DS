package leetcode

// LeetCode #1314 - Matrix Block Sum
//
// A prefix-sum table answers every clipped k-neighborhood as one rectangle sum.
func matrixBlockSum(mat [][]int, k int) [][]int {
	rows, cols := len(mat), len(mat[0])
	prefix := make([][]int, rows+1)
	for i := range prefix {
		prefix[i] = make([]int, cols+1)
	}
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			prefix[row+1][col+1] = mat[row][col] + prefix[row][col+1] + prefix[row+1][col] - prefix[row][col]
		}
	}
	answer := make([][]int, rows)
	for row := 0; row < rows; row++ {
		answer[row] = make([]int, cols)
		for col := 0; col < cols; col++ {
			top := max(0, row-k)
			left := max(0, col-k)
			bottom := min(rows-1, row+k)
			right := min(cols-1, col+k)
			answer[row][col] = prefix[bottom+1][right+1] - prefix[top][right+1] - prefix[bottom+1][left] + prefix[top][left]
		}
	}
	return answer
}

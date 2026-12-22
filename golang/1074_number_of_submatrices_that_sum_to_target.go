package leetcode

// LeetCode #1074 - Number of Submatrices That Sum to Target
//
// Each pair of columns is compressed into row sums, and a prefix map counts the contiguous stretches of those sums that equal the target.
func numSubmatrixSumTarget(matrix [][]int, target int) int {
	rows, cols := len(matrix), len(matrix[0])
	count := 0
	for left := 0; left < cols; left++ {
		rowSum := make([]int, rows)
		for right := left; right < cols; right++ {
			for row := 0; row < rows; row++ {
				rowSum[row] += matrix[row][right]
			}
			prefix := 0
			seen := map[int]int{0: 1}
			for _, value := range rowSum {
				prefix += value
				count += seen[prefix-target]
				seen[prefix]++
			}
		}
	}
	return count
}

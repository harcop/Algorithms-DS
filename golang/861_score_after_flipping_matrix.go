package leetcode

// LeetCode #861 - Score After Flipping Matrix
//
// Every row is turned so its highest bit is set, then each later column keeps whichever bit is more common.
func matrixScore(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	score := rows << (cols - 1)
	for col := 1; col < cols; col++ {
		ones := 0
		for row := 0; row < rows; row++ {
			if grid[row][col] == grid[row][0] {
				ones++
			}
		}
		score += max(ones, rows-ones) << (cols - 1 - col)
	}
	return score
}

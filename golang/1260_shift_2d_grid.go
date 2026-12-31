package leetcode

// LeetCode #1260 - Shift 2D Grid
//
// The grid is read as one ring of cells, and each value is written k steps ahead on that ring.
func shiftGrid(grid [][]int, k int) [][]int {
	rows, cols := len(grid), len(grid[0])
	total := rows * cols
	k %= total
	answer := make([][]int, rows)
	for i := range answer {
		answer[i] = make([]int, cols)
	}
	for i := 0; i < total; i++ {
		next := (i + k) % total
		answer[next/cols][next%cols] = grid[i/cols][i%cols]
	}
	return answer
}

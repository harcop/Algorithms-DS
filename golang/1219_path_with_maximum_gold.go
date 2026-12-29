package leetcode

// LeetCode #1219 - Path with Maximum Gold
//
// Every gold cell starts a depth-first walk that collects cells once and keeps the richest path found.
func getMaximumGold(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	var walk func(row, col int) int
	walk = func(row, col int) int {
		if row < 0 || col < 0 || row >= rows || col >= cols || grid[row][col] == 0 {
			return 0
		}
		gold := grid[row][col]
		grid[row][col] = 0
		best := 0
		for _, step := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			best = max(best, walk(row+step[0], col+step[1]))
		}
		grid[row][col] = gold
		return gold + best
	}
	answer := 0
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			answer = max(answer, walk(row, col))
		}
	}
	return answer
}

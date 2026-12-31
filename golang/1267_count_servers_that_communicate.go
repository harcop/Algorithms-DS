package leetcode

// LeetCode #1267 - Count Servers that Communicate
//
// A server communicates when its row or its column holds at least one other server.
func countServers(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	rowCount := make([]int, rows)
	colCount := make([]int, cols)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] == 1 {
				rowCount[r]++
				colCount[c]++
			}
		}
	}
	answer := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] == 1 && (rowCount[r] > 1 || colCount[c] > 1) {
				answer++
			}
		}
	}
	return answer
}

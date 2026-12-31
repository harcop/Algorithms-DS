package leetcode

// LeetCode #1254 - Number of Closed Islands
//
// Land that can reach the border is flooded away, and each remaining land group is a closed island.
func closedIsland(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	var flood func(int, int)
	flood = func(row, col int) {
		if row < 0 || col < 0 || row >= rows || col >= cols || grid[row][col] == 1 {
			return
		}
		grid[row][col] = 1
		flood(row+1, col)
		flood(row-1, col)
		flood(row, col+1)
		flood(row, col-1)
	}
	for i := 0; i < rows; i++ {
		flood(i, 0)
		flood(i, cols-1)
	}
	for j := 0; j < cols; j++ {
		flood(0, j)
		flood(rows-1, j)
	}
	closed := 0
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			if grid[i][j] == 0 {
				closed++
				flood(i, j)
			}
		}
	}
	return closed
}

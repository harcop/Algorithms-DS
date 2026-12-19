package leetcode

// LeetCode #1020 - Number of Enclaves
//
// Land that can walk to the boundary is cleared, and the land that remains is enclosed.
func numEnclaves(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	var clear func(int, int)
	clear = func(row, col int) {
		if row < 0 || col < 0 || row >= rows || col >= cols || grid[row][col] == 0 {
			return
		}
		grid[row][col] = 0
		clear(row+1, col)
		clear(row-1, col)
		clear(row, col+1)
		clear(row, col-1)
	}
	for row := 0; row < rows; row++ {
		clear(row, 0)
		clear(row, cols-1)
	}
	for col := 0; col < cols; col++ {
		clear(0, col)
		clear(rows-1, col)
	}
	enclosed := 0
	for _, row := range grid {
		for _, cell := range row {
			enclosed += cell
		}
	}
	return enclosed
}

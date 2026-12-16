package leetcode

// LeetCode #980 - Unique Paths III
//
// Every empty square is walked exactly once, and a path counts when the end is reached with none left over.
func uniquePathsIII(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	empty, startRow, startCol := 0, 0, 0
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			if grid[row][col] == 0 {
				empty++
			}
			if grid[row][col] == 1 {
				startRow, startCol = row, col
			}
		}
	}
	var walk func(int, int, int) int
	walk = func(row, col, remaining int) int {
		if row < 0 || col < 0 || row >= rows || col >= cols || grid[row][col] == -1 {
			return 0
		}
		if grid[row][col] == 2 {
			if remaining == 0 {
				return 1
			}
			return 0
		}
		saved := grid[row][col]
		grid[row][col] = -1
		if saved == 0 {
			remaining--
		}
		paths := walk(row+1, col, remaining) + walk(row-1, col, remaining) + walk(row, col+1, remaining) + walk(row, col-1, remaining)
		grid[row][col] = saved
		return paths
	}
	return walk(startRow, startCol, empty)
}

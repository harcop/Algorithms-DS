package leetcode

// LeetCode #994 - Rotting Oranges
//
// Rotten oranges spread one step at a time, and any fresh orange left afterward can never rot.
func orangesRotting(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	queue := [][2]int{}
	fresh := 0
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			if grid[row][col] == 2 {
				queue = append(queue, [2]int{row, col})
				continue
			}
			if grid[row][col] == 1 {
				fresh++
			}
		}
	}
	minutes := 0
	directions := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for len(queue) > 0 && fresh > 0 {
		minutes++
		next := [][2]int{}
		for _, cell := range queue {
			for _, direction := range directions {
				row, col := cell[0]+direction[0], cell[1]+direction[1]
				if row < 0 || col < 0 || row >= rows || col >= cols || grid[row][col] != 1 {
					continue
				}
				grid[row][col] = 2
				fresh--
				next = append(next, [2]int{row, col})
			}
		}
		queue = next
	}
	if fresh > 0 {
		return -1
	}
	return minutes
}

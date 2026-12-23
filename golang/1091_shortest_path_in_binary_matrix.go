package leetcode

// LeetCode #1091 - Shortest Path in Binary Matrix
//
// A breadth-first walk visits open cells in eight directions, and the first arrival at the far corner is the shortest path length.
func shortestPathBinaryMatrix(grid [][]int) int {
	n := len(grid)
	if grid[0][0] == 1 || grid[n-1][n-1] == 1 {
		return -1
	}
	type cell struct {
		row, col int
	}
	queue := []cell{{0, 0}}
	grid[0][0] = 1
	length := 1
	dirs := [][2]int{{-1, -1}, {-1, 0}, {-1, 1}, {0, -1}, {0, 1}, {1, -1}, {1, 0}, {1, 1}}
	for len(queue) > 0 {
		next := []cell{}
		for _, current := range queue {
			if current.row == n-1 && current.col == n-1 {
				return length
			}
			for _, dir := range dirs {
				row, col := current.row+dir[0], current.col+dir[1]
				if row < 0 || col < 0 || row >= n || col >= n || grid[row][col] == 1 {
					continue
				}
				grid[row][col] = 1
				next = append(next, cell{row, col})
			}
		}
		queue = next
		length++
	}
	return -1
}

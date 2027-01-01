package leetcode

// LeetCode #1293 - Shortest Path in a Grid with Obstacles Elimination
//
// Breadth-first search stores the fewest eliminations used to reach each cell, and a later visit is kept only when it spends fewer obstacles.
func shortestPath(grid [][]int, k int) int {
	rows, cols := len(grid), len(grid[0])
	if rows == 1 && cols == 1 {
		return 0
	}
	type cell struct{ row, col, used int }
	seen := make([][]int, rows)
	for i := range seen {
		seen[i] = make([]int, cols)
		for j := range seen[i] {
			seen[i][j] = -1
		}
	}
	queue := []cell{{0, 0, 0}}
	seen[0][0] = 0
	steps := 0
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for len(queue) > 0 {
		steps++
		for size := len(queue); size > 0; size-- {
			current := queue[0]
			queue = queue[1:]
			for _, step := range dirs {
				row, col := current.row+step[0], current.col+step[1]
				if row < 0 || col < 0 || row >= rows || col >= cols {
					continue
				}
				used := current.used + grid[row][col]
				if used > k {
					continue
				}
				if row == rows-1 && col == cols-1 {
					return steps
				}
				if seen[row][col] != -1 && seen[row][col] <= used {
					continue
				}
				seen[row][col] = used
				queue = append(queue, cell{row, col, used})
			}
		}
	}
	return -1
}

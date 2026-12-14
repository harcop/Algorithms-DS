package leetcode

// LeetCode #934 - Shortest Bridge
//
// One island is painted, then a breadth-first search counts the water cells crossed before the other island.
func shortestBridge(grid [][]int) int {
	n := len(grid)
	directions := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	queue := make([][2]int, 0)
	var paint func(int, int)
	paint = func(row, col int) {
		if row < 0 || col < 0 || row >= n || col >= n || grid[row][col] != 1 {
			return
		}
		grid[row][col] = 2
		queue = append(queue, [2]int{row, col})
		for _, step := range directions {
			paint(row+step[0], col+step[1])
		}
	}
	found := false
	for row := 0; row < n && !found; row++ {
		for col := 0; col < n && !found; col++ {
			if grid[row][col] == 1 {
				paint(row, col)
				found = true
			}
		}
	}
	steps := 0
	for len(queue) > 0 {
		next := make([][2]int, 0)
		for _, cell := range queue {
			for _, step := range directions {
				row, col := cell[0]+step[0], cell[1]+step[1]
				if row < 0 || col < 0 || row >= n || col >= n || grid[row][col] == 2 {
					continue
				}
				if grid[row][col] == 1 {
					return steps
				}
				grid[row][col] = 2
				next = append(next, [2]int{row, col})
			}
		}
		queue = next
		steps++
	}
	return steps
}

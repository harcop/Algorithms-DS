package leetcode

// LeetCode #1162 - As Far from Land as Possible
//
// Every land cell starts a search, and the last water cell reached is the farthest from land.
func maxDistanceFromLand(grid [][]int) int {
	n := len(grid)
	board := make([][]int, n)
	queue := [][2]int{}
	for row := 0; row < n; row++ {
		board[row] = append([]int(nil), grid[row]...)
		for col := 0; col < n; col++ {
			if board[row][col] == 1 {
				queue = append(queue, [2]int{row, col})
			}
		}
	}
	if len(queue) == 0 || len(queue) == n*n {
		return -1
	}
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	distance := -1
	for len(queue) > 0 {
		for size := len(queue); size > 0; size-- {
			cell := queue[0]
			queue = queue[1:]
			for _, dir := range dirs {
				row, col := cell[0]+dir[0], cell[1]+dir[1]
				if row < 0 || col < 0 || row >= n || col >= n || board[row][col] == 1 {
					continue
				}
				board[row][col] = 1
				queue = append(queue, [2]int{row, col})
			}
		}
		distance++
	}
	return distance
}

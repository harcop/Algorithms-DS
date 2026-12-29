package leetcode

// LeetCode #1210 - Minimum Moves to Reach Target with Rotations
//
// A breadth-first search walks the snake's tail cell and orientation through every slide and rotation.
func minimumMoves(grid [][]int) int {
	n := len(grid)
	seen := make([][][2]bool, n)
	for i := range seen {
		seen[i] = make([][2]bool, n)
	}
	type state struct{ row, col, vertical int }
	queue := []state{{0, 0, 0}}
	seen[0][0][0] = true
	for moves := 0; len(queue) > 0; moves++ {
		for size := len(queue); size > 0; size-- {
			current := queue[0]
			queue = queue[1:]
			r, c, v := current.row, current.col, current.vertical
			if r == n-1 && c == n-2 && v == 0 {
				return moves
			}
			next := []state{}
			if v == 0 {
				if c+2 < n && grid[r][c+2] == 0 {
					next = append(next, state{r, c + 1, 0})
				}
				if r+1 < n && grid[r+1][c] == 0 && grid[r+1][c+1] == 0 {
					next = append(next, state{r + 1, c, 0}, state{r, c, 1})
				}
			} else {
				if r+2 < n && grid[r+2][c] == 0 {
					next = append(next, state{r + 1, c, 1})
				}
				if c+1 < n && grid[r][c+1] == 0 && grid[r+1][c+1] == 0 {
					next = append(next, state{r, c + 1, 1}, state{r, c, 0})
				}
			}
			for _, s := range next {
				if !seen[s.row][s.col][s.vertical] {
					seen[s.row][s.col][s.vertical] = true
					queue = append(queue, s)
				}
			}
		}
	}
	return -1
}

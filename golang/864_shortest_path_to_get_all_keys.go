package leetcode

// LeetCode #864 - Shortest Path to Get All Keys
//
// The search remembers the cell and which keys have already been collected.
func shortestPathAllKeys(grid []string) int {
	rows, cols := len(grid), len(grid[0])
	startR, startC, needed := 0, 0, 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			switch ch := grid[r][c]; {
			case ch == '@':
				startR, startC = r, c
			case ch >= 'a' && ch <= 'f':
				needed |= 1 << (ch - 'a')
			}
		}
	}
	seen := make([][][]bool, rows)
	for r := range seen {
		seen[r] = make([][]bool, cols)
		for c := range seen[r] {
			seen[r][c] = make([]bool, needed+1)
		}
	}
	type cell struct{ r, c, keys int }
	queue := []cell{{startR, startC, 0}}
	seen[startR][startC][0] = true
	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	steps := 0
	for len(queue) > 0 {
		next := make([]cell, 0, len(queue))
		for _, cur := range queue {
			if cur.keys == needed {
				return steps
			}
			for _, dir := range dirs {
				r, c := cur.r+dir[0], cur.c+dir[1]
				if r < 0 || c < 0 || r >= rows || c >= cols || grid[r][c] == '#' {
					continue
				}
				keys := cur.keys
				ch := grid[r][c]
				if ch >= 'A' && ch <= 'F' && keys&(1<<(ch-'A')) == 0 {
					continue
				}
				if ch >= 'a' && ch <= 'f' {
					keys |= 1 << (ch - 'a')
				}
				if seen[r][c][keys] {
					continue
				}
				seen[r][c][keys] = true
				next = append(next, cell{r, c, keys})
			}
		}
		queue = next
		steps++
	}
	return -1
}

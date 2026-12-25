package leetcode

// LeetCode #1139 - Largest 1-Bordered Square
//
// Each cell stores how far a run of ones continues down and right, and the largest square whose four sides stay inside those runs is kept.
func largest1BorderedSquare(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	down := make([][]int, rows)
	right := make([][]int, rows)
	for row := range down {
		down[row] = make([]int, cols)
		right[row] = make([]int, cols)
	}
	for row := rows - 1; row >= 0; row-- {
		for col := cols - 1; col >= 0; col-- {
			if grid[row][col] == 0 {
				continue
			}
			down[row][col], right[row][col] = 1, 1
			if row+1 < rows {
				down[row][col] += down[row+1][col]
			}
			if col+1 < cols {
				right[row][col] += right[row][col+1]
			}
		}
	}
	limit := rows
	if cols < limit {
		limit = cols
	}
	for side := limit; side > 0; side-- {
		for row := 0; row <= rows-side; row++ {
			for col := 0; col <= cols-side; col++ {
				if down[row][col] >= side && right[row][col] >= side && right[row+side-1][col] >= side && down[row][col+side-1] >= side {
					return side * side
				}
			}
		}
	}
	return 0
}
